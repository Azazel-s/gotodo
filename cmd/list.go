/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/Azazel-s/gotodo/internal/task"
	"github.com/spf13/cobra"
)

var listFilter string

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List task",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := task.Load()
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks yet.")
			return nil
		}

		for _, t := range tasks {
			status := " "
			if t.Done {
				status = "✓"
			}
			fmt.Printf("[%s] #%d %s (priority=%s, due=%s)\n", status, t.ID, t.Title, t.Priority, t.Due)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listFilter, "filter", "f", "all", "filter: all|done|todo|high|over|due")
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
