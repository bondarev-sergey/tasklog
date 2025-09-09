package task

type TaskManager struct {
	tasks  []Task
	nextID int
}

func NewEmptyTaskManager() *TaskManager {
	return &TaskManager{
		tasks:  make([]Task, 0),
		nextID: 1,
	}
}

func NewTaskManager(loadedTasks []Task) *TaskManager {
	return &TaskManager{
		tasks:  loadedTasks,
		nextID: len(loadedTasks) + 1,
	}
}

func (tm *TaskManager) AddTask(title, description string) *Task {
	task := NewTask(tm.nextID, title, description)
	tm.tasks = append(tm.tasks, *task)
	tm.nextID++
	return task
}

func (tm *TaskManager) GetTasks() []Task {
	return tm.tasks
}

func (tm *TaskManager) GetTaskByID(id int) *Task {
	for i := range tm.tasks {
		if id == tm.tasks[i].ID {
			return &tm.tasks[i]
		}
	}
	return nil
}

func (tm *TaskManager) UpdateTask(updatedTask *Task) {
	for i := range tm.tasks {
		if updatedTask.ID == tm.tasks[i].ID {
			tm.tasks[i] = *updatedTask
			break
		}
	}
}
