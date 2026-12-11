package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/waro163/requests"
	"github.com/waro163/requests/hooks"
)

type MyRuntimeHook struct {
	hooks.NoOps
	http.Client
	accountId string
}

func NewMyRuntimeHook(accountId string) *MyRuntimeHook {
	return &MyRuntimeHook{
		Client:    *http.DefaultClient,
		accountId: accountId,
	}
}

func (h *MyRuntimeHook) WithAccountId(accountId string) *MyRuntimeHook {
	cp := *h
	cp.accountId = accountId
	return &cp
}

func (h *MyRuntimeHook) PrepareRequest(ctx context.Context, req *http.Request) error {
	// you can get token from cache
	treq, err := http.NewRequest(http.MethodGet, "your_token_url?accountId="+h.accountId, nil)
	if err != nil {
		return err
	}
	resp, err := h.Client.Do(treq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to get token: %s", resp.Status)
	}
	token, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	// You can store the token to cache
	req.Header.Set("Access-Token", string(token))
	return nil
}

func main() {
	runtimeHook := NewMyRuntimeHook("")

	req, _ := http.NewRequest(http.MethodGet, "your_api_url", nil)

	requests.UseLastGlobalHook(&hooks.Logger{})
	url := "http://localhost:8081/ping?a=12&c=ab"
	// url := "https://baidu.com"
	cli := requests.NewClient()

	req, err := http.NewRequest(http.MethodGet, url, strings.NewReader(`{"name":"davis","app_id":19}`))
	if err != nil {
		fmt.Println("new request error, ", err)
		return
	}
	res, err := cli.DoRequestWithRuntimeHook(context.Background(), req, runtimeHook.WithAccountId("current_account_id"))
	if err != nil {
		fmt.Println("do request error, ", err)
		return
	}
	defer res.Body.Close()
	fmt.Println(res.StatusCode)
	body, err := io.ReadAll(res.Body)
	fmt.Println(string(body), err)
}
