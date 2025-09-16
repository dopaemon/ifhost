package main

import (
	"context"
	_ "errors"
	"os"
	"fmt"
	"net"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
)

func getHostInfo(host string) {
	ips, err := net.LookupIP(host)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for _, ip := range ips {
		fmt.Println(ip.String())
	}
}

func main() {
	var host string

	cmd := &cobra.Command{
		Use:   "ifhost [flags]",
		Short: "Run ifhost Program !!!",
		Long: `A little program get Host Infomation

It doesn’t really do anything, but that’s the point.™`,
		Example: `
# Run it:
ifhost

# Run it with short argument:
ifhost -H "example.com"

# Run it with arguments:
ifhost --host "example.com"
`,
		RunE: func(c *cobra.Command, _ []string) error {
			if c.Flags().Changed("host") {
				getHostInfo(host)
			} else {
				c.Println("You ran the root command. Now try --help.")
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&host, "host", "H", "127.0.0.1", "Server host address")

	cmd.SetHelpCommand(&cobra.Command{Hidden: true})
	cmd.CompletionOptions.DisableDefaultCmd = true

	if err := fang.Execute(
		context.Background(),
		cmd,
		fang.WithNotifySignal(os.Interrupt, os.Kill),
	); err != nil {
		os.Exit(1)
	}
}
