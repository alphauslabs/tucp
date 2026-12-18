package invoice

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/alphauslabs/blue-internal-go/tucp/v1"
	"github.com/alphauslabs/blue-sdk-go/pkg/logger"
	"github.com/alphauslabs/tucp/pkg/connection"
	"github.com/spf13/cobra"
)

var (
	longRunning bool
	orgId       string
)

func normalizeOrgIds(raw string) string {
	parts := strings.Split(raw, ",")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		if id := strings.TrimSpace(p); id != "" {
			cleaned = append(cleaned, id)
		}
	}
	return strings.Join(cleaned, ",")
}

func PrioritizeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prioritize",
		Short: "Prioritize invoice calculations for a time",
		Long: `Prioritize invoice calculations over normal daily calculations for a period of time.

Pass --org <orgId> (or a comma-separated list of org IDs) to prioritize those MSP(s)
ahead of other MSPs' invoice calculations as well as daily calculations.`,
		Run: func(cmd *cobra.Command, args []string) {
			targetOrg := normalizeOrgIds(orgId)
			if cmd.Flags().Changed("org") && targetOrg == "" {
				logger.Error("--org must contain at least one non-empty orgId.")
				return
			}

			ctx := context.Background()
			con, err := connection.New(ctx)
			if err != nil {
				logger.Errorf("connection.New failed: %v", err)
				return
			}

			defer con.Close()
			client := tucp.NewTuControlPlaneClient(con)
			req := &tucp.PrioritizeInvoiceRequest{
				OrgId: targetOrg,
			}

			if longRunning {
				tick := time.NewTicker(40 * time.Second)
				defer tick.Stop()

				statusMsg := "Prioritizing invoice... enter ^C to stop"
				if targetOrg != "" {
					statusMsg = "Prioritizing invoice for [" + targetOrg + "]... enter ^C to stop"
				}
				logger.Info(statusMsg)
				ctxx, cancel := context.WithCancel(ctx)
				defer cancel()

				sigch := make(chan os.Signal, 1)
				go func() {
					signal.Notify(sigch, syscall.SIGINT, syscall.SIGTERM)
					<-sigch
					cancel()
				}()
				_, err := client.PrioritizeInvoice(ctxx, req)
				if err != nil {
					logger.Errorf("PrioritizeInvoice failed: %v", err)
					return
				}
				for {
					select {
					case <-ctxx.Done():
						logger.Info("Stopping prioritize invoice...")
						return
					case <-tick.C:
						_, err := client.PrioritizeInvoice(ctxx, req)
						if err != nil {
							logger.Errorf("PrioritizeInvoice failed: %v", err)
							return
						}

						logger.Info(statusMsg)
					}
				}
			} else {
				resp, err := client.PrioritizeInvoice(ctx, req)
				if err != nil {
					logger.Errorf("PrioritizeInvoice failed: %v", err)
					return
				}

				logger.Info(resp.Message)
			}
		},
	}
	cmd.Flags().BoolVar(&longRunning, "long", false, "Use this flag when you want to prioritize for a longer period of time")
	cmd.Flags().StringVar(&orgId, "org", "", "Optional orgId (mspId) or comma-separated list of orgIds to prioritize ahead of other MSPs' invoice calculations")
	cmd.Flags().SortFlags = false
	return cmd
}
