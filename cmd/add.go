/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/Azazel-s/gotodo/internal/task"
	"github.com/spf13/cobra"
)

var (
	addPriority string
	addDue      string
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !task.ValidPriority(addPriority) {
			return fmt.Errorf("invalid priority %q: use low|med|high", addPriority)
		}
		if !task.ValidDue(addDue) {
			return fmt.Errorf("invalid due %q: use YYYY-MM-DD", addDue)
		}

		tasks, err := task.Load()
		if err != nil {
			return err
		}

		t := task.Task{
			ID:       task.NextID(tasks),
			Title:    args[0],
			Priority: addPriority,
			Due:      addDue,
		}
		tasks = append(tasks, t)

		if err := task.Save(tasks); err != nil {
			return err
		}

		fmt.Printf("Added #%d: %s\n", t.ID, t.Title)
		path, _ := task.StorePath()
		fmt.Printf("Saved to %s\n", path)
		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&addPriority, "priority", "p", "med", "priority: low|med|high")
	addCmd.Flags().StringVarP(&addDue, "due", "d", "", "due date YYYY-MM-DD")
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
