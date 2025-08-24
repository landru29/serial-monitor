package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/landru29/serial-monitor/internal/display"
	"github.com/landru29/serial-monitor/internal/transport/serial"
	"github.com/spf13/cobra"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)

	cmd, err := mainCommand()
	if err != nil {
		panic(err)
	}

	go func() {
		<-signalCh

		cancel()
	}()

	if err := cmd.ExecuteContext(ctx); err != nil {
		panic(err)
	}
}

func mainCommand() (*cobra.Command, error) {
	var opts options

	if err := processOptions(&opts); err != nil {
		return nil, err
	}

	output := &cobra.Command{
		Use:   "serial-monitor",
		Short: "monitor on serial port",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := serial.New(cmd.Context(), opts.PortName, opts.BitRate)
			if err != nil {
				return err
			}

			screen := display.New(cmd.Context(), func(texts ...string) {
				client.Send(cmd.Context(), texts...)
			})

			client.SetResponseHandler(func(ctx context.Context, b []byte, err error) {
				if err == nil {
					io.Copy(screen, bytes.NewBuffer(b))
				}
			})

			return screen.Start()
		},
	}

	output.Flags().IntVarP(&opts.BitRate, "bit-rate", "b", opts.BitRate, "Bit rate")
	output.Flags().VarP(&opts.PortName, "port", "p", "Port name")

	return output, nil
}
