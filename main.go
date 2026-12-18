package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"context"
	"io"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"
)

func balance_inqury(BALANCE_INQURY_URL string, API_KEY string) {
	req, err := http.NewRequest(http.MethodGet, BALANCE_INQURY_URL, nil)
	if err != nil {
		panic(err)
	}
	auth_val := fmt.Sprintf("Bearer %s", API_KEY)
	req.Header.Set("Authorization", auth_val)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("status:", resp.StatusCode)
	fmt.Println("content-type:", resp.Header.Get("Content-Type"))

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}

func model_inqury(BASE_URL string, API_KEY string) {
	ctx := context.Background()
	client := openai.NewClient(
		option.WithBaseURL(BASE_URL),
		option.WithAPIKey(API_KEY),
		option.WithRequestTimeout(10*time.Second),
	)

	page, err := client.Models.List(ctx)
	if err != nil {
		log.Fatalf("Error fetching model list:%v", err)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(page.Data); err != nil {
		log.Fatalf("Error encode model list:%v", err)
	}
}

func chat_client(API_KEY string, MODEL string, BASE_URL string, question string) {
	ctx := context.Background()
	client := openai.NewClient(
		option.WithBaseURL(BASE_URL),
		option.WithAPIKey(API_KEY),
		option.WithRequestTimeout(30*time.Second),
	)

	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Model: MODEL,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(resp.OutputText())
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file:%v", err)
	}

	BASE_URL := os.Getenv("BASE_URL")
	BALANCE_INQURY_URL := os.Getenv("BALANCE_INQURY_URL")
	MODEL := os.Getenv("MODEL")
	DEEPSEEK_API_KEY := os.Getenv("DEEPSEEK_API_KEY")

	done := make(chan bool)
	args := os.Args

	switch arg := args[1]; arg {
	case "-m", "--model":
		go func() {
			model_inqury(BASE_URL, DEEPSEEK_API_KEY)
			close(done)
		}()

	case "-b", "--blance":
		go func() {
			balance_inqury(BALANCE_INQURY_URL, DEEPSEEK_API_KEY)
			close(done)
		}()

	case "-c", "--chat":
		chatCmd := flag.NewFlagSet("chat", flag.ExitOnError)
		question := chatCmd.String("question", "", "input your question")
		_ = chatCmd.Parse(args[2:])
		if *question == "" {
			log.Fatal("question cannot be empty")
		}

		go func() {
			chat_client(DEEPSEEK_API_KEY, MODEL, BASE_URL, *question)
			close(done)
		}()

	default:
		fmt.Println("usage: main <option>")
		close(done)
	}

	<-done
}
