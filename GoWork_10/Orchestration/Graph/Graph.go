package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/eino/compose"
	"github.com/joho/godotenv"
	"log"
)

func Graph() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	ctx := context.Background()
	g := compose.NewGraph[string, string]()
	lambda0 := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
		if input == "1" {
			return "毫猫", nil
		} else if input == "2" {
			return "耄耋", nil
		} else if input == "3" {
			return "device", nil
		}
		return "", nil
	})
	lambda1 := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
		return "喵！", nil
	})
	lambda2 := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
		return input + "哈！", nil
	})
	lambda3 := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
		return input + "没有人类了！", nil
	})
	err = g.AddLambdaNode("lambda0", lambda0)
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddLambdaNode("lambda1", lambda1)
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddLambdaNode("lambda2", lambda2)
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddLambdaNode("lambda3", lambda3)
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddBranch("lambda0", compose.NewGraphBranch(func(ctx context.Context, in string) (endNode string, err error) {
		if in == "毫猫" {
			return "lambda1", nil
		} else if in == "耄耋" {
			return "lambda2", nil
		} else if in == "device" {
			return "lambda3", nil
		}
		return compose.END, nil
	}, map[string]bool{"lambda1": true, "lambda2": true, "lambda3": true, compose.END: true}))
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddEdge(compose.START, "lambda0")
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddEdge("lambda1", compose.END)
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddEdge("lambda2", compose.END)
	if err != nil {
		log.Fatal(err)
	}
	err = g.AddEdge("lambda3", compose.END)
	if err != nil {
		log.Fatal(err)
	}
	r, err := g.Compile(ctx)
	if err != nil {
		log.Fatal(err)
	}
	answer, err := r.Invoke(ctx, "1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(answer)
}
