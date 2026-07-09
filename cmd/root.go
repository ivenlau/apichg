package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"apichg/internal/agent"
	"apichg/internal/config"
	"apichg/internal/detect"
	apienv "apichg/internal/env"
	"apichg/internal/store"
	"apichg/internal/update"

	"github.com/spf13/cobra"
)

var (
	appFlag   string
	quietFlag bool
	jsonFlag  bool
	agentFlag string
)

// NewRootCmd creates the root Cobra command with all subcommands.
func NewRootCmd(s *store.Store, registry *agent.Registry) *cobra.Command {
	root := &cobra.Command{
		Use:   "apichg",
		Short: "Manage AI Coding Agent API configurations",
		Long: `apichg is a TUI+CLI tool for managing API providers across multiple AI Coding Agents.

Run without arguments to launch the interactive TUI.
Use subcommands for CLI-based management.`,
		Run: func(cmd *cobra.Command, args []string) {
			// Running with --app or --json without subcommands shows status
			showProviderStatus(s, registry)
		},
	}

	root.PersistentFlags().StringVar(&appFlag, "app", "", "Target agent (claude, codex, gemini, opencode, hermes, openclaw)")
	root.PersistentFlags().BoolVarP(&quietFlag, "quiet", "q", false, "Quiet output")
	root.PersistentFlags().BoolVar(&jsonFlag, "json", false, "JSON output")

	// Provider subcommands
	root.AddCommand(providerCmd(s, registry))
	// Quick use command
	root.AddCommand(useCmd(s, registry))
	// Config subcommands
	root.AddCommand(configCmd(s, registry))
	// Env subcommands
	root.AddCommand(envCmd(registry))
	// Detect subcommand
	root.AddCommand(detectCmd(registry))
	// Update command
	root.AddCommand(updateCmd())
	// Version command
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("apichg %s\n", update.CurrentVersion)
		},
	})

	return root
}

// ─── Provider Commands ──────────────────────────────────────────────────────

func providerCmd(s *store.Store, registry *agent.Registry) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "provider",
		Short: "Manage API providers",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all providers",
		Run: func(cmd *cobra.Command, args []string) {
			agentID := resolveAgent(registry)
			providers, err := s.ListProviders(agentID)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				return
			}
			if jsonFlag {
				data, _ := json.MarshalIndent(providers, "", "  ")
				fmt.Println(string(data))
				return
			}
			currentID, _ := s.GetCurrentProviderID(agentID)
			for _, p := range providers {
				marker := "  "
				if p.ID == currentID {
					marker = "* "
				}
				fmt.Printf("%s%s (%s)\n", marker, p.Name, p.ID)
			}
			if len(providers) == 0 {
				fmt.Println("No providers. Use 'apichg provider add' to create one.")
			}
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "current",
		Short: "Show current provider",
		Run: func(cmd *cobra.Command, args []string) {
			agentID := resolveAgent(registry)
			currentID, err := s.GetCurrentProviderID(agentID)
			if err != nil || currentID == "" {
				fmt.Println("No provider selected.")
				return
			}
			p, err := s.GetProvider(currentID)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				return
			}
			if jsonFlag {
				data, _ := json.MarshalIndent(p, "", "  ")
				fmt.Println(string(data))
				return
			}
			fmt.Printf("Current: %s (%s)\n", p.Name, p.ID)
			cfg, err := s.GetAgentConfig(currentID, resolveAgent(registry))
			if err == nil {
				fmt.Printf("  API Key: %s\n", maskKey(cfg.APIKey))
				fmt.Printf("  Base URL: %s\n", cfg.BaseURL)
				for _, m := range cfg.Models {
					marker := "  "
					if m.IsDefault {
						marker = "* "
					}
					fmt.Printf("  %s%s (enabled: %v)\n", marker, m.ModelID, m.Enabled)
				}
			}
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show all agents' provider status",
		Run: func(cmd *cobra.Command, args []string) {
			showProviderStatus(s, registry)
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "switch [provider-id]",
		Short: "Switch to a provider",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			switchProvider(s, registry, args[0])
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "delete [provider-id]",
		Short: "Delete a provider",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if err := s.DeleteProvider(args[0]); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				return
			}
			if !quietFlag {
				fmt.Printf("Deleted provider: %s\n", args[0])
			}
		},
	})

	return cmd
}

// ─── Use Command ────────────────────────────────────────────────────────────

func useCmd(s *store.Store, registry *agent.Registry) *cobra.Command {
	return &cobra.Command{
		Use:   "use [provider-id]",
		Short: "Quick switch to a provider",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			switchProvider(s, registry, args[0])
		},
	}
}

// ─── Config Commands ────────────────────────────────────────────────────────

func configCmd(s *store.Store, registry *agent.Registry) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		Run: func(cmd *cobra.Command, args []string) {
			showProviderStatus(s, registry)
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Show configuration file paths",
		Run: func(cmd *cobra.Command, args []string) {
			for _, a := range registry.ListAdapters() {
				status := "✗"
				if a.IsInitialized() {
					status = "✓"
				}
				fmt.Printf("%s %s: %s\n", status, a.Name(), a.ConfigPath())
			}
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "backup",
		Short: "Backup current configuration",
		Run: func(cmd *cobra.Command, args []string) {
			adapter := registry.Get(resolveAgent(registry))
			if adapter == nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Unknown agent\n")
				return
			}
			if !adapter.IsInitialized() {
				fmt.Printf("%s is not initialized, nothing to backup.\n", adapter.Name())
				return
			}
			if err := config.Backup(adapter.ConfigPath()); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Backup failed: %v\n", err)
				return
			}
			if !quietFlag {
				fmt.Printf("Backed up %s\n", adapter.ConfigPath())
			}
		},
	})

	return cmd
}

// ─── Env Commands ───────────────────────────────────────────────────────────

func envCmd(registry *agent.Registry) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "env",
		Short: "Environment checks",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Check environment variable conflicts",
		Run: func(cmd *cobra.Command, args []string) {
			conflicts := apienv.CheckConflicts(resolveAgent(registry))
			if jsonFlag {
				data, _ := json.MarshalIndent(conflicts, "", "  ")
				fmt.Println(string(data))
				return
			}
			if len(conflicts) == 0 {
				fmt.Println("✓ No environment variable conflicts detected.")
				return
			}
			for _, c := range conflicts {
				fmt.Printf("⚠ %s = %s (set in %s)\n", c.Name, c.Current, c.Source)
			}
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "tools",
		Short: "Check installed CLI tools",
		Run: func(cmd *cobra.Command, args []string) {
			for _, a := range registry.ListAdapters() {
				status := "✗ not detected"
				if a.IsInitialized() {
					status = "✓ installed"
				}
				fmt.Printf("  %s %s: %s\n", a.Icon(), a.Name(), status)
			}
		},
	})

	return cmd
}

// ─── Detect Command ─────────────────────────────────────────────────────────

func detectCmd(registry *agent.Registry) *cobra.Command {
	return &cobra.Command{
		Use:   "detect",
		Short: "Detect installed agents",
		Run: func(cmd *cobra.Command, args []string) {
			results := detect.InstalledAgents(registry)
			if jsonFlag {
				data, _ := json.MarshalIndent(results, "", "  ")
				fmt.Println(string(data))
				return
			}
			for _, r := range results {
				status := "✗"
				if r.Initialized {
					status = "✓"
				}
				fmt.Printf("%s %s (%s)\n", status, r.AgentID, r.ConfigPath)
			}
		},
	}
}

// ─── Update Command ─────────────────────────────────────────────────────────

func updateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Check for updates and self-update",
		Run: func(cmd *cobra.Command, args []string) {
			needsUpdate, latest, err := update.NeedsUpdate(update.CurrentVersion)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Failed to check for updates: %v\n", err)
				return
			}
			if !needsUpdate {
				fmt.Printf("✓ apichg is up to date (%s)\n", update.CurrentVersion)
				return
			}
			fmt.Printf("New version available: %s (current: %s)\n", latest.TagName, update.CurrentVersion)
			fmt.Print("Updating... ")
			if err := update.SelfUpdate(); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "\nUpdate failed: %v\n", err)
				fmt.Println("Please download manually from:", latest.HTMLURL)
				return
			}
			fmt.Println("✓ Updated to", latest.TagName)
		},
	}
}

// ─── Helpers ──────────────────────────────────────────────────────────────

func resolveAgent(registry *agent.Registry) string {
	if appFlag != "" {
		return appFlag
	}
	return registry.DefaultAgent()
}

func switchProvider(s *store.Store, registry *agent.Registry, providerID string) {
	agentID := resolveAgent(registry)

	// Verify provider exists
	p, err := s.GetProvider(providerID)
	if err != nil {
		fmt.Printf("Error: provider '%s' not found\n", providerID)
		return
	}

	if err := s.SetCurrentProvider(agentID, providerID); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	results := config.ApplyToAll(s, providerID, registry)

	if jsonFlag {
		data, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(data))
		return
	}

	if !quietFlag {
		fmt.Printf("✓ Switched to provider: %s\n", p.Name)
		for _, r := range results {
			if r.Skipped {
				continue
			}
			if r.Error != "" {
				fmt.Printf("  ✗ %s: %s\n", r.AgentID, r.Error)
			} else {
				fmt.Printf("  ✓ %s\n", r.AgentID)
			}
		}
	}
}

func showProviderStatus(s *store.Store, registry *agent.Registry) {
	agentID := resolveAgent(registry)
	currentID, _ := s.GetCurrentProviderID(agentID)

	type agentStatus struct {
		Agent    string `json:"agent"`
		Provider string `json:"provider"`
		Model    string `json:"model"`
		Status   string `json:"status"`
	}

	var statuses []agentStatus
	for _, a := range registry.ListAdapters() {
		status := agentStatus{
			Agent:  a.Name(),
			Status: "not initialized",
		}
		if a.IsInitialized() {
			status.Status = "ready"
		}
		if currentID != "" {
			cfg, err := s.GetAgentConfig(currentID, a.ID())
			if err == nil {
				status.Provider = currentID
				for _, m := range cfg.Models {
					if m.IsDefault && m.Enabled {
						status.Model = m.ModelID
						break
					}
				}
				if cfg.APIKey != "" {
					status.Status = "configured"
				}
			}
		}
		statuses = append(statuses, status)
	}

	if jsonFlag {
		data, _ := json.MarshalIndent(statuses, "", "  ")
		fmt.Println(string(data))
		return
	}

	fmt.Println("Agent Status:")
	for _, st := range statuses {
		icon := "✗"
		if st.Status == "configured" {
			icon = "✓"
		} else if st.Status == "ready" {
			icon = "○"
		}
		modelStr := ""
		if st.Model != "" {
			modelStr = " (" + st.Model + ")"
		}
		fmt.Printf("  %s %s: %s%s\n", icon, st.Agent, st.Status, modelStr)
	}
}

func maskKey(key string) string {
	if key == "" {
		return "(not set)"
	}
	if len(key) <= 8 {
		return strings.Repeat("*", len(key))
	}
	return key[:4] + "…" + key[len(key)-4:]
}
