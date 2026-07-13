package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
	"os"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  os.Getenv("CHAT_API_KEY"),
		BaseURL: os.Getenv("CHAT_BASE_URL"),
		Model:   os.Getenv("CHAT_CHAT_MODEL"),
	})
	if err != nil {
		panic(err)
	}
	lambda := compose.InvokableLambda(func(ctx context.Context, input string) (output []*schema.Message, err error) {
		desuma := input + "回答结尾加上desuwa"
		output = []*schema.Message{
			{
				Role:    schema.User,
				Content: desuma,
			},
		}
		return output, nil
	})
	chain := compose.NewChain[string, *schema.Message]()
	chain.AppendLambda(lambda).AppendChatModel(model)
	r, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}
	answer, err := r.Invoke(ctx, "你好，你可以告诉我你的名字吗")
	if err != nil {
		panic(err)
	}
	fmt.Println(answer.Content)

}
