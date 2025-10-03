package main

import (
	"fmt"
)

type Task struct {
	title       string
	description string
	done        bool
}

type TaskManager struct {
	tasks []*Task
}

func (t *TaskManager) addtask(title, description string) {
	var task = &Task{
		title:       title,
		description: description,
		done:        false,
	}
	t.tasks = append(t.tasks, task)
	fmt.Printf("Задача добавлена: %s\n", title)
}

func (t *TaskManager) mark_as_done(index int) {
	if index >= 0 && index < len(t.tasks) {
		t.tasks[index].done = true
		fmt.Printf("Задача выполнена: %s\n", t.tasks[index].title)
	} else {
		fmt.Println("Некорректная задача")
	}
}

func (t *TaskManager) removetask(index int) {
	if index >= 0 && index < len(t.tasks) {
		t.tasks = append(t.tasks[:index], t.tasks[index+1:]...)
		fmt.Printf("Задача удалена: %s\n", t.tasks[index].title)
	} else {
		fmt.Println("Некорректная задача")
	}
}

func (t *TaskManager) filter() []*Task {
	completed := make([]*Task, 0)
	for _, tt := range t.tasks {
		if tt.done {
			completed = append(completed, tt)
		}
	}
	fmt.Printf("Количество выполненных задач: %d\n", len(completed))
	return completed
}

func main() {
	tasks := TaskManager{}
	tasks.addtask("Утренние дела", "зарядка, чистка зубов, завтрак")
	tasks.addtask("Собраться к учёбе", "взять нужные тетради, учебники, пенал")
	tasks.mark_as_done(0)
	tasks.filter()
	tasks.removetask(0)
}
