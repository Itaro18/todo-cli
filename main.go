package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

type Todo struct {
	ID        int
	Task      string
	Completed bool
}

var rootCmd = &cobra.Command{
	Use:   "taskman",
	Short: "A personal task manager",
	Long: `taskman is a CLI task manager that helps you organize your work.

Store tasks locally with priorities, mark them complete, and keep
track of your productivity over time.`,
	// PersistentPreRun:  loadTasks,
	// PersistentPostRun: saveTasks,
}

var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task",
	Long:  "Add a new task with description and optional priority (high, medium, low)",
	Args:  cobra.MinimumNArgs(1),
	Run:   WriteTodos,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long:  "List tasks with optional filtering by completion status",
	Run:   PrintTodos,
}

var completeCmd = &cobra.Command{
	Use:   "complet [task-id]",
	Short: "Mark a task as completed",
	Args:  cobra.ExactArgs(1),
	Run:   MarkComplete,
}

var deleteCmd = &cobra.Command{
	Use:   "delete [task-id]",
	Short: "Delete a task",
	Args:  cobra.ExactArgs(1),
	Run:   Delete,
}

func init() {

	// Add subcommands
	rootCmd.AddCommand(addCmd, listCmd, completeCmd, deleteCmd)

}
func PrintTodos(cmd *cobra.Command, args []string) {
	var todos []Todo
	if _, err := os.Stat("todos.json"); os.IsNotExist(err) {
		fmt.Println("todos.json doesnt exits")
		os.Exit(1)
	}

	data, err := os.ReadFile("todos.json")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := json.Unmarshal(data, &todos); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println(todos)
}

func ReadTodos() ([]Todo, error) {
	var todos []Todo
	if _, err := os.Stat("todos.json"); os.IsNotExist(err) {
		fmt.Println("todos.json doesnt exits")
		return todos, err
	}

	data, err := os.ReadFile("todos.json")
	if err != nil {
		fmt.Println(err)
		return todos, err
	}

	if err := json.Unmarshal(data, &todos); err != nil {
		fmt.Println(err)
		return nil, err
	}
	return todos, nil
}

func WriteTodos(cmd *cobra.Command, args []string) {

	todos, err := ReadTodos()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	task := strings.Join(args, " ")

	l := len(todos)

	index := todos[l-1].ID

	var newTodo = Todo{
		ID:        index + 1,
		Task:      task,
		Completed: false,
	}
	todos = append(todos, newTodo)
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := os.WriteFile("todos.json", data, 0644); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("Todo added")

}

func MarkComplete(cmd *cobra.Command, args []string) {
	todos, err := ReadTodos()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Invalid task ID: %s\n", args[0])
		os.Exit(1)
	}

	for i, todo := range todos {
		if todo.ID == id {
			todos[i].Completed = true
			break
		}
	}
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := os.WriteFile("todos.json", data, 0644); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}

func Delete(cmd *cobra.Command, args []string) {
	todos, err := ReadTodos()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Invalid task ID: %s\n", args[0])
		os.Exit(1)
	}
	for i, todo := range todos {
		if todo.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			break
		}
	}
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := os.WriteFile("todos.json", data, 0644); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
