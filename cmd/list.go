package cmd

import (
	"CLI_TODO/internal"
	"fmt"

	"github.com/spf13/cobra"
)

var listcmd = &cobra.Command{
	Use:   "list",
	Short: "Показать список задач",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Список задач:")
		tasks, err := internal.LoadTasks()
		if err != nil {
			fmt.Println(nil)
		}
		if len(tasks) == 0 {
			fmt.Println("Задач нет")
		}
		for _, task := range tasks {
			fmt.Printf("%d. %s: %t\n", task.ID, task.Name, task.Status)
		}
	},
}

func init() {
	rootCmd.AddCommand(listcmd)
}
