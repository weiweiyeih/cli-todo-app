package main

func main() {
	// create an empty Todos
	todos := Todos{}
	storage := NewStorage[Todos]("todos.json")
	storage.Load(&todos) // if not exist, create a new one
	// todos.add("Buy milk")
	// todos.add("Buy breadk")
	// fmt.Printf("%+v\n\n", todos)
	// todos.delete(0)
	// fmt.Printf("%+v", todos)
	// todos.toggle(0)
	// todos.print()

	cmdFlags := newCmdFlags()
	cmdFlags.Execute(&todos)

	storage.Save(todos)
}

// go run ./ -list
