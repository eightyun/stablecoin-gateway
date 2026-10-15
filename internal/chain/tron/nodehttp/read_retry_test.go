package nodehttp_test

import (
	"context"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/eightyun/stablecoin-gateway/internal/chain/tron/nodehttp"
	"github.com/eightyun/stablecoin-gateway/internal/wallet"
)

type readRetryTransport func(*http.Request) (*http.Response, error)

func (transport readRetryTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func readRetryResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestReadRetryRecoversTransientFailure(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		code int
	}{
		{name: "EOF", err: io.EOF},
		{name: "截断连接", err: io.ErrUnexpectedEOF},
		{name: "请求超时", err: os.ErrDeadlineExceeded},
		{name: "连接重置", err: syscall.ECONNRESET},
		{name: "HTTP429", code: http.StatusTooManyRequests},
		{name: "HTTP503", code: http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls int
			observer := &nodeObserverStub{}
			client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3, Observer: observer}, &http.Client{Transport: readRetryTransport(func(request *http.Request) (*http.Response, error) {
				calls++
				body, err := io.ReadAll(request.Body)
				if err != nil || string(body) != "{}" || request.Method != "POST" || request.URL.Path != "/walletsolidity/getnowblock" {
					t.Fatalf("重试改变只读请求: %s %s %s %v", request.Method, request.URL.Path, body, err)
				}
				if calls == 1 {
					if test.err != nil {
						return nil, test.err
					}
					return readRetryResponse(test.code, "{}"), nil
				}
				return readRetryResponse(200, blockJSON(nil)), nil
			})})
			if err != nil {
				t.Fatal(err)
			}
			head, err := client.SolidifiedHead(context.Background())
			if err != nil || head.Hash != blockHash || calls != 2 || len(observer.failures) != 1 || observer.exhausted != 0 {
				t.Fatalf("瞬态恢复 head=%+v err=%v calls=%d failures=%d exhausted=%d", head, err, calls, len(observer.failures), observer.exhausted)
			}
		})
	}
}

type truncatedRetryBody struct{ closed bool }

func (*truncatedRetryBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (body *truncatedRetryBody) Close() error        { body.closed = true; return nil }

func TestReadRetryClosesFailedBody(t *testing.T) {
	failed := &truncatedRetryBody{}
	var calls int
	client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3}, &http.Client{Transport: readRetryTransport(func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return &http.Response{StatusCode: 200, Body: failed, Header: make(http.Header)}, nil
		}
		if !failed.closed {
			t.Fatal("重试前未关闭失败响应体")
		}
		return readRetryResponse(200, blockJSON(nil)), nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SolidifiedHead(context.Background()); err != nil || calls != 2 || !failed.closed {
		t.Fatalf("响应读取恢复 calls=%d closed=%v err=%v", calls, failed.closed, err)
	}
}

func TestReadRetryLimitsAndDefaultCompatibility(t *testing.T) {
	for _, attempts := range []int{0, 1, 2, 3} {
		t.Run(strconv.Itoa(attempts), func(t *testing.T) {
			var calls int
			observer := &nodeObserverStub{}
			client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: attempts, Observer: observer}, &http.Client{Transport: readRetryTransport(func(*http.Request) (*http.Response, error) {
				calls++
				return nil, io.EOF
			})})
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.SolidifiedHead(context.Background())
			want := max(attempts, 1)
			if !errors.Is(err, io.EOF) || calls != want || len(observer.failures) != want || observer.exhausted != 1 {
				t.Fatalf("有界失败 calls=%d want=%d err=%v observer=%+v", calls, want, err, observer)
			}
		})
	}
	for _, invalid := range []int{-1, 4} {
		if _, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: invalid}, nil); !errors.Is(err, nodehttp.ErrInvalidConfig) {
			t.Fatalf("非法轮数 %d 应被拒绝: %v", invalid, err)
		}
	}
}

func TestReadRetryDoesNotRepeatPermanentFailures(t *testing.T) {
	for _, test := range []struct {
		name string
		code int
		body string
		err  error
	}{
		{name: "未授权", code: 401, body: "{}"},
		{name: "请求错误", code: 400, body: "{}"},
		{name: "节点业务拒绝", code: 200, body: `{"Error":"rejected"}`},
		{name: "无效JSON", code: 200, body: `{"broken"`},
		{name: "JSON类型错误", code: 200, body: `[]`},
		{name: "无效区块", code: 200, body: `{}`},
		{name: "响应超限", code: 200, body: strings.Repeat("x", 1000)},
		{name: "证书不可信", err: x509.UnknownAuthorityError{}},
		{name: "证书域名不符", err: x509.HostnameError{Certificate: &x509.Certificate{}, Host: "node.invalid"}},
		{name: "非临时传输错误", err: errors.New("permanent transport failure")},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls int
			client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3, MaxResponseBytes: 500}, &http.Client{Transport: readRetryTransport(func(*http.Request) (*http.Response, error) {
				calls++
				if test.err != nil {
					return nil, test.err
				}
				return readRetryResponse(test.code, test.body), nil
			})})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.SolidifiedHead(context.Background()); err == nil || calls != 1 {
				t.Fatalf("确定性故障被重复或忽略: calls=%d err=%v", calls, err)
			}
		})
	}
}

func TestReadRetryRespectsCancellationAndBudget(t *testing.T) {
	for _, cancelDuringRequest := range []bool{false, true} {
		var ctx context.Context
		var cancel context.CancelFunc
		if cancelDuringRequest {
			ctx, cancel = context.WithCancel(context.Background())
		} else {
			ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
		}
		var calls atomic.Int64
		client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3}, &http.Client{Transport: readRetryTransport(func(*http.Request) (*http.Response, error) {
			calls.Add(1)
			if cancelDuringRequest {
				cancel()
				return nil, context.Canceled
			}
			return nil, io.EOF
		})})
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.SolidifiedHead(ctx)
		cancel()
		want := context.DeadlineExceeded
		if cancelDuringRequest {
			want = context.Canceled
		}
		if !errors.Is(err, want) || calls.Load() > 1 || (cancelDuringRequest && calls.Load() != 1) {
			t.Fatalf("未遵守上下文预算: calls=%d err=%v", calls.Load(), err)
		}
	}
}

func TestReadRetryHonorsDeferredHTTPRetry(t *testing.T) {
	var calls int
	client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3}, &http.Client{Transport: readRetryTransport(func(*http.Request) (*http.Response, error) {
		calls++
		response := readRetryResponse(429, "{}")
		response.Header.Set("Retry-After", "60")
		return response, nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SolidifiedHead(context.Background()); !errors.Is(err, nodehttp.ErrInvalidResponse) || calls != 1 {
		t.Fatalf("不应抢跑服务端等待窗口: calls=%d err=%v", calls, err)
	}
}

func TestReadRetryDoesNotRequestAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls int
	client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3}, &http.Client{Transport: readRetryTransport(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, io.EOF
	})})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SolidifiedHead(ctx); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("取消后仍请求节点: calls=%d err=%v", calls, err)
	}
}

func TestReadRetryUsesBackupBeforeRepeating(t *testing.T) {
	var hosts []string
	client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://primary.invalid,https://backup.invalid", Network: "tron-nile", ReadAttempts: 3}, &http.Client{Transport: readRetryTransport(func(request *http.Request) (*http.Response, error) {
		hosts = append(hosts, request.URL.Host)
		if request.URL.Host == "primary.invalid" || len(hosts) == 2 {
			return nil, io.EOF
		}
		return readRetryResponse(200, blockJSON(nil)), nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := client.SolidifiedHead(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	want := "primary.invalid,backup.invalid,primary.invalid,backup.invalid,backup.invalid"
	if strings.Join(hosts, ",") != want {
		t.Fatalf("节点轮询顺序 = %v", hosts)
	}
}

func TestReadRetryDoesNotRelaxSnapshotHeadCheck(t *testing.T) {
	var heads, balances int
	client, err := nodehttp.New(nodehttp.Config{BaseURL: "https://node.invalid", Network: "tron-nile", ReadAttempts: 3}, &http.Client{Transport: readRetryTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/walletsolidity/getnowblock":
			heads++
			body := blockJSON(nil)
			if heads > 1 {
				body = strings.Replace(body, `"number":1`, `"number":2`, 1)
				body = strings.Replace(body, blockHash, "0000000000000002"+strings.Repeat("a", 48), 1)
			}
			return readRetryResponse(200, body), nil
		case "/walletsolidity/triggerconstantcontract":
			balances++
			if balances == 1 {
				return nil, io.EOF
			}
			return readRetryResponse(200, `{"constant_result":["`+strings.Repeat("0", 63)+`1"],"result":{"result":true}}`), nil
		default:
			t.Fatalf("意外请求路径 %s", request.URL.Path)
			return nil, errors.New("unexpected path")
		}
	})})
	if err != nil {
		t.Fatal(err)
	}
	_, err = wallet.CollectSnapshot(context.Background(), client,
		wallet.Asset{ID: "test-usdt", Network: "tron-nile", ContractAddress: "TXYZopYRdj2D9XRtbG411XZZ3kM5VkAeBf"},
		[]wallet.Wallet{{ID: "123e4567-e89b-42d3-a456-426614174000", AssetID: "test-usdt", Address: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb", Role: "hot"}},
	)
	if !errors.Is(err, wallet.ErrHeadChanged) || heads != 2 || balances != 2 {
		t.Fatalf("跨头采样不应因RPC重试而通过: heads=%d balances=%d err=%v", heads, balances, err)
	}
}
