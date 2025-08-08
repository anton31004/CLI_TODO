package cmd

import (
	"CLI_TODO/internal"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var donecmd = &cobra.Command{
	Use:   "done [номер задачи]",
	Short: "Используется для пометки выполненых задач",
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])

		if err != nil {
			fmt.Println("ID должен быть числом")
		}

		tasks, err := internal.LoadTasks()
		if err != nil {
			fmt.Println(err)
		}

		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Status = true
				err = internal.SaveTasks(tasks)
				if err != nil {
					fmt.Println(err)
				}
				break
			}
		}
		fmt.Printf("Задача %d отмеченная как выполненная\n", id)
	},
}

func init() {
	rootCmd.AddCommand(donecmd)
}
