package cli

import (
	"fmt"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/bytedance/sonic"
	publicclient "github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/client/cli/namespace"
	"github.com/micro-community/micro/v6/client/cli/util"
	pb "github.com/micro-community/micro/v6/proto/auth"
	"github.com/micro-community/micro/v6/service/auth"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	"github.com/micro-community/micro/v6/service/context"
	"github.com/urfave/cli/v2"
)

func listAccounts(ctx *cli.Context) error {
	cli := pb.NewAccountsService("auth", compatv3.WrapClient(legacyclient.DefaultClient))

	env, err := util.GetEnv(ctx)
	if err != nil {
		return err
	}
	ns, err := namespace.Get(env.Name)
	if err != nil {
		return fmt.Errorf("Error getting namespace: %v", err)
	}

	rsp, err := cli.List(context.DefaultContext, &pb.ListAccountsRequest{
		Options: &pb.Options{Namespace: ns},
	}, publicclient.WithServiceToken())
	if err != nil {
		return fmt.Errorf("Error listing accounts: %v", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 8, 1, '\t', 0)
	defer w.Flush()

	fmt.Fprintln(w, strings.Join([]string{"ID", "Name", "Scopes", "Metadata"}, "\t\t"))
	for _, r := range rsp.Accounts {
		var metadata string
		for k, v := range r.Metadata {
			metadata = fmt.Sprintf("%v%v=%v ", metadata, k, v)
		}
		scopes := strings.Join(r.Scopes, ", ")

		if len(metadata) == 0 {
			metadata = "n/a"
		}
		if len(scopes) == 0 {
			scopes = "n/a"
		}

		fmt.Fprintln(w, strings.Join([]string{r.Id, r.Name, scopes, metadata}, "\t\t"))
	}

	return nil
}

func createAccount(ctx *cli.Context) error {
	if ctx.Args().Len() == 0 {
		return fmt.Errorf("Missing argument: ID")
	}

	env, err := util.GetEnv(ctx)
	if err != nil {
		return err
	}
	ns, err := namespace.Get(env.Name)
	if err != nil {
		return fmt.Errorf("Error getting namespace: %v", err)
	}
	if len(ctx.String("namespace")) > 0 {
		ns = ctx.String("namespace")
	}

	options := []auth.GenerateOption{auth.WithIssuer(ns)}
	if len(ctx.StringSlice("scopes")) > 0 {
		options = append(options, auth.WithScopes(ctx.StringSlice("scopes")...))
	}
	if len(ctx.String("secret")) > 0 {
		options = append(options, auth.WithSecret(ctx.String("secret")))
	}
	acc, err := auth.Generate(ctx.Args().First(), options...)
	if err != nil {
		return fmt.Errorf("Error creating account: %v", err)
	}

	json, _ := sonic.Marshal(acc)
	fmt.Printf("Account created: %v\n", string(json))
	return nil
}

func deleteAccount(ctx *cli.Context) error {
	if ctx.Args().Len() == 0 {
		return fmt.Errorf("Missing argument: ID")
	}
	cli := pb.NewAccountsService("auth", compatv3.WrapClient(legacyclient.DefaultClient))

	env, err := util.GetEnv(ctx)
	if err != nil {
		return err
	}
	ns, err := namespace.Get(env.Name)
	if err != nil {
		return fmt.Errorf("Error getting namespace: %v", err)
	}

	_, err = cli.Delete(context.DefaultContext, &pb.DeleteAccountRequest{
		Id:      ctx.Args().First(),
		Options: &pb.Options{Namespace: ns},
	}, publicclient.WithServiceToken())
	if err != nil {
		return fmt.Errorf("Error deleting account: %v", err)
	}

	return nil
}

func updateAccount(ctx *cli.Context) error {
	if ctx.Args().Len() == 0 {
		return fmt.Errorf("Missing argument: ID")
	}

	env, err := util.GetEnv(ctx)
	if err != nil {
		return err
	}
	ns, err := namespace.Get(env.Name)
	if err != nil {
		return fmt.Errorf("Error getting namespace: %v", err)
	}
	if len(ctx.String("namespace")) > 0 {
		ns = ctx.String("namespace")
	}

	cli := pb.NewAccountsService("auth", compatv3.WrapClient(legacyclient.DefaultClient))

	_, err = cli.ChangeSecret(context.DefaultContext, &pb.ChangeSecretRequest{
		Id:        ctx.Args().First(),
		OldSecret: ctx.String("old_secret"),
		NewSecret: ctx.String("new_secret"),
		Options:   &pb.Options{Namespace: ns},
	}, publicclient.WithServiceToken())

	if err != nil {
		return fmt.Errorf("Error updating accounts: %v", err)
	}

	fmt.Printf("Account updated\n")
	return nil
}
