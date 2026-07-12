package main

import (
	"context"
	"log"

	"mcpclimb/dbhandler"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func GetLatestWinner(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	name, err := dbhandler.GetLatestWinnerName()
	if err != nil {
		return nil, Output{}, err
	}

	return nil, Output{Result: name}, nil
}

func GetLatestEventDate(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	date, err := dbhandler.GetLatestEventDate()
	if err != nil {
		return nil, Output{}, err
	}

	return nil, Output{Result: date}, nil
}

func GetTopWinners(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	winners, err := dbhandler.GetTopWinners()
	if err != nil {
		return nil, Output{}, err
	}

	return nil, Output{Result: winners}, nil
}

func Run() {
	server := mcp.NewServer(&mcp.Implementation{Name: "getClimberInfo", Version: "v0.0.1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "get_latest_winner", Description: "Get Latest Climbing Competition Winner"}, GetLatestWinner)
	mcp.AddTool(server, &mcp.Tool{Name: "get_latest_event_date", Description: "Get Latest Climbing Competition Event Date"}, GetLatestEventDate)
	mcp.AddTool(server, &mcp.Tool{Name: "get_top_winners", Description: "Get Top 10 Climbers With Most Competition Wins"}, GetTopWinners)

	err := server.Run(context.Background(), &mcp.StdioTransport{})
	if err != nil {
		log.Fatal(err)
	}
}
