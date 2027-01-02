/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/Azazel-s/gotodo/internal/task"
	"github.com/fatih/color"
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

		filtered, err := task.Filter(tasks, listFilter)
		if err != nil {
			return err
		}

		if len(filtered) == 0 {
			fmt.Printf("No tasks match filter %q.\n", listFilter)
			return nil
		}

		filtered = task.SortByDue(filtered)

		high := color.New(color.FgBlue, color.Bold)
		med := color.New(color.FgYellow)
		done := color.New(color.Faint)
		overdue := color.New(color.FgRed)
		ok := color.New(color.FgGreen)

		for _, t := range filtered {
			var line *color.Color
			switch {
			case t.Done:
				line = done
			case task.IsOverdue(t):
				line = overdue
			case t.Priority == "high":
				line = high
			case t.Priority == "med":
				line = med
			default:
				line = nil
			}

			status := " "
			if t.Done {
				status = ok.Sprint("✓")
			}

			text := fmt.Sprintf("[%s] #%d %s (priority=%s, due=%s)", status, t.ID, t.Title, t.Priority, t.Due)
			if line != nil {
				line.Println(text)
			} else {
				fmt.Println(text)
			}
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
