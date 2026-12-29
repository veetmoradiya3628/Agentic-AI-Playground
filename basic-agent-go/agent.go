package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	_ "time/tzdata" // Embeds IANA timezone DB so it works on Windows/minimal containers

	"github.com/joho/godotenv"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
	"google.golang.org/genai"
)

type timeArgs struct {
	Timezone string `json:"timezone" jsonschema:"IANA timezone name for the city, e.g., Asia/Kolkata or America/New_York"`
}

type timeResult struct {
	Timezone string `json:"timezone"`
	Time     string `json:"time"`
}

func getCurrentTime(_ agent.Context, args timeArgs) (timeResult, error) {
	loc, err := time.LoadLocation(args.Timezone)
	if err != nil {
		return timeResult{}, fmt.Errorf("invalid timezone %q: %w", args.Timezone, err)
	}
	return timeResult{
		Timezone: args.Timezone,
		Time:     time.Now().In(loc).Format(time.RFC1123),
	}, nil
}

func main() {
	ctx := context.Background()
	_ = godotenv.Load()

	model, err := gemini.NewModel(ctx, "gemini-3.5-flash-lite", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	timeTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_current_time",
			Description: "Returns the current local date and time for an IANA timezone.",
		},
		getCurrentTime,
	)
	if err != nil {
		log.Fatalf("Failed to create tool: %v", err)
	}

	timeAgent, err := llmagent.New(llmagent.Config{
		Name:        "hello_time_agent",
		Model:       model,
		Description: "Tells the current time in a specified city.",
		Instruction: "You are a helpful assistant that tells the current time in a city. Convert the city to its IANA timezone (e.g., Asia/Kolkata for Bengaluru) and call get_current_time.",
		Tools:       []tool.Tool{timeTool},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(timeAgent),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
