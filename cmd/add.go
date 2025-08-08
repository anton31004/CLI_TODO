package cmd

import (
	"CLI_TODO/internal"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var addcmd = &cobra.Command{
	Use:   "add [task text]",
	Short: "Добавить новую задачу",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		tasktext := strings.Join(args, " ")
		fmt.Println("Добавлена задача:", tasktext)
		tasks, err := internal.LoadTasks()
		if err != nil {
			fmt.Println("Ошибка загрузки:", err)
		}
		id := 1
		if len(tasks) > 0 {
			id = tasks[len(tasks)-1].ID + 1
		}

		newTask := internal.Task{
			ID:     id,
			Name:   tasktext,
			Status: false,
			Date:   time.Now(),
		}

		tasks = append(tasks, newTask)
		err = internal.SaveTasks(tasks)
		if err != nil {
			fmt.Println(err)
		}
	},
}

func init() {
	rootCmd.AddCommand(addcmd)
}
