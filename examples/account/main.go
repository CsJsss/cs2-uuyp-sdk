// Command account checks the current UUYP session against a mock or the live API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	uuyp "github.com/CsJsss/cs2-uuyp-sdk/sdk"
)

func main() {
	live := flag.Bool("live", false, "query UUYP using YOUPIN_TOKEN")
	flag.Parse()

	var opts []uuyp.Option
	if *live {
		token := strings.TrimSpace(os.Getenv("YOUPIN_TOKEN"))
		if token == "" {
			log.Fatal("请设置 YOUPIN_TOKEN")
		}
		opts = append(opts, uuyp.WithToken(token))
	} else {
		server := mockServer()
		defer server.Close()
		opts = append(opts, uuyp.WithToken("demo"), uuyp.WithBaseURL(server.URL))
		fmt.Println("使用本地模拟服务")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := checkAccount(ctx, opts...); err != nil {
		log.Fatal(err)
	}
	fmt.Println("已获取账号信息")
}

func checkAccount(ctx context.Context, opts ...uuyp.Option) error {
	client, err := uuyp.New(opts...)
	if err != nil {
		return err
	}
	user, _, err := client.AccountAPI.GetUserInfo(ctx).Execute()
	if err != nil {
		return err
	}
	if err := uuyp.CheckCode(int(user.Code)); err != nil {
		return err
	}
	if user.Data.GetUserId() == 0 {
		return errors.New("响应缺少用户 ID")
	}
	return nil
}
