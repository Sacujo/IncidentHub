package main

import "fmt"

type Incident struct {
	ID       string
	Title    string
	Priority string
	Status   string
	OpenedBy string
	Service  string
}

func main() {
	incident := Incident{
		ID:       "INC000041197814",
		Title:    "Задержка поступления остатков",
		Priority: "3 - Средний",
		Status:   "Открыт",
		OpenedBy: "Гурьян Игорь Сергеевич",
		Service:  "RMS",
	}

	fmt.Println("ID:", incident.ID)
	fmt.Println("Title:", incident.Title)
	fmt.Println("Priority:", incident.Priority)
	fmt.Println("Status:", incident.Status)
	fmt.Println("OpenedBy:", incident.OpenedBy)
	fmt.Println("Service:", incident.Service)
}
