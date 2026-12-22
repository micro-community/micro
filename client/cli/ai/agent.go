package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	agentpb "github.com/micro-community/micro/v3/agent/proto"
	publicclient "github.com/micro-community/micro/v3/client"
	cliutil "github.com/micro-community/micro/v3/client/cli/util"
	"github.com/micro-community/micro/v3/cmd"
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	publicregistry "github.com/micro-community/micro/v3/registry"
	legacyclient "github.com/micro-community/micro/v3/service/client"
	legacyregistry "github.com/micro-community/micro/v3/service/registry"
	"github.com/urfave/cli/v2"
)

type agentSummary struct {
	Name    string   `json:"name"`
	Version string   `json:"version,omitempty"`
	Skills  []string `json:"skills,omitempty"`
	Nodes   []string `json:"nodes,omitempty"`
}

func registeredAgentMetadata(service *publicregistry.Service) map[string]string {
	if service.Metadata["type"] == "agent" || service.Metadata["agent"] == "v1" {
		return service.Metadata
	}
	for _, node := range service.Nodes {
		if node.Metadata["type"] == "agent" || node.Metadata["agent"] == "v1" {
			return node.Metadata
		}
	}
	return nil
}

func listRegisteredAgents(reg publicregistry.Registry) ([]agentSummary, error) {
	services, err := reg.ListServices()
	if err != nil {
		return nil, err
	}
	agents := make([]agentSummary, 0)
	for _, listed := range services {
		full, err := reg.GetService(listed.Name)
		if err != nil || len(full) == 0 {
			continue
		}
		service := full[0]
		metadata := registeredAgentMetadata(service)
		if metadata == nil {
			continue
		}
		agent := agentSummary{Name: service.Name, Version: service.Version}
		if services := strings.TrimSpace(metadata["services"]); services != "" {
			agent.Skills = strings.Split(services, ",")
			for i := range agent.Skills {
				agent.Skills[i] = strings.TrimSpace(agent.Skills[i])
			}
		}
		for _, node := range service.Nodes {
			agent.Nodes = append(agent.Nodes, node.Address)
		}
		agents = append(agents, agent)
	}
	sort.Slice(agents, func(i, j int) bool { return agents[i].Name < agents[j].Name })
	return agents, nil
}

func runAgentList(*cli.Context, []string) ([]byte, error) {
	agents, err := listRegisteredAgents(compatv3.WrapRegistry(legacyregistry.DefaultRegistry))
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(agents, "", "  ")
}

func runAgentAsk(c *cli.Context, args []string) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("usage: micro agent ask <name> <message>")
	}
	timeout, err := time.ParseDuration(c.String("request_timeout"))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	opts := []publicclient.CallOption{publicclient.WithServiceToken()}
	if address := c.String("address"); address != "" {
		opts = append(opts, publicclient.WithAddress(address))
	}
	service := agentpb.NewAgentService(args[0], compatv3.WrapClient(legacyclient.DefaultClient))
	response, err := service.Chat(ctx, &agentpb.ChatRequest{Message: strings.Join(args[1:], " ")}, opts...)
	if err != nil {
		return nil, err
	}
	if c.String("output") == "raw" {
		return []byte(response.Reply), nil
	}
	return json.MarshalIndent(response, "", "  ")
}

func streamAgentChat(ctx context.Context, service agentpb.AgentService, request *agentpb.ChatRequest, writer io.Writer, opts ...publicclient.CallOption) error {
	stream, err := service.StreamChat(ctx, request, opts...)
	if err != nil {
		return err
	}
	defer stream.Close()
	for {
		response, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := io.WriteString(writer, response.Reply); err != nil {
			return err
		}
	}
}

func runAgentStream(c *cli.Context) error {
	args := c.Args().Slice()
	if len(args) < 2 {
		return errors.New("usage: micro agent stream <name> <message>")
	}
	timeout, err := time.ParseDuration(c.String("request_timeout"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	opts := []publicclient.CallOption{publicclient.WithServiceToken()}
	if address := c.String("address"); address != "" {
		opts = append(opts, publicclient.WithAddress(address))
	}
	service := agentpb.NewAgentService(args[0], compatv3.WrapClient(legacyclient.DefaultClient))
	writer := io.Writer(os.Stdout)
	if c.App.Writer != nil {
		writer = c.App.Writer
	}
	if err := streamAgentChat(ctx, service, &agentpb.ChatRequest{Message: strings.Join(args[1:], " ")}, writer, opts...); err != nil {
		return err
	}
	_, err = fmt.Fprintln(writer)
	return err
}

func init() {
	cmd.Register(&cli.Command{
		Name:  "agent",
		Usage: "Interact with registered agents",
		Subcommands: []*cli.Command{
			{Name: "list", Usage: "List registered agents", Action: cliutil.Print(runAgentList)},
			{
				Name:   "stream",
				Usage:  "Stream an agent reply, e.g. micro agent stream assistant 'hello'",
				Action: runAgentStream,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "address", EnvVars: []string{"MICRO_ADDRESS"}, Usage: "Call a specific agent node"},
					&cli.StringFlag{Name: "request_timeout", Value: "30s", Usage: "Agent stream timeout"},
				},
			},
			{
				Name:   "ask",
				Usage:  "Ask an agent, e.g. micro agent ask assistant 'hello'",
				Action: cliutil.Print(runAgentAsk),
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "address", EnvVars: []string{"MICRO_ADDRESS"}, Usage: "Call a specific agent node"},
					&cli.StringFlag{Name: "output, o", Value: "json", EnvVars: []string{"MICRO_OUTPUT"}, Usage: "Output format: json or raw"},
					&cli.StringFlag{Name: "request_timeout", Value: "30s", Usage: "Agent request timeout"},
				},
			},
		},
	})
}
