package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	// 替换成你自己的配置
	apiKey := "tp-c5z17vxcik0r1czcsnyzxpp2pr1k6y84n63hohvufl9chjas"
	baseURL := "https://token-plan-cn.xiaomimimo.com/v1"
	fullUrl := baseURL + "/chat/completions"

	// 标准对话请求体
	reqBody, _ := json.Marshal(map[string]any{
		"model": "mimo-v2.5",
		"messages": []map[string]string{
			{"role": "user", "content": "测试"},
		},
		"temperature": 0.7,
	})

	req, err := http.NewRequest("POST", fullUrl, bytes.NewBuffer(reqBody))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 方案1：标准OpenAI Bearer（大部分大模型代理默认）
	//req.Header.Set("Authorization", "Bearer "+apiKey)

	// 方案2：无Bearer，直接填key（国内平台常用，方案1不行就注释1，启用2）
	//req.Header.Set("Authorization", apiKey)

	// 方案3：自定义Header，部分平台用X-API-Key
	req.Header.Set("X-API-Key", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("请求失败：", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("状态码：%d\n响应原文：\n%s\n", resp.StatusCode, string(body))
}
