package main

import (
	"fmt"
	"time"
)

type Event struct {
	ID           int
	Title        string
	Description  string
	Date         time.Time
	Location     string
	MaxAttendees int
	Attendees    []string
}

type EventManager struct {
	Events []*Event
	id     int
}

func (em *EventManager) create_event(title, desc, loc string, att int, date time.Time) *Event {
	em.id++
	var event = &Event{
		ID:           em.id,
		Title:        title,
		Description:  desc,
		Date:         date,
		Location:     loc,
		MaxAttendees: att,
	}
	em.Events = append(em.Events, event)
	fmt.Printf("Мероприятие \"%s\" создано\n", title)
	return event
}

func (e *Event) reg(name string) bool {
	if len(e.Attendees) < e.MaxAttendees {
		e.Attendees = append(e.Attendees, name)
		fmt.Printf("Участник %s зарегистрирован на мероприятие \"%s\"\n", name, e.Title)
		return true
	}
	fmt.Println("Мероприятие заполнено")
	return false
}

func (e *Event) unreg(name string) bool {
	for idx, att := range e.Attendees {
		if att == name {
			e.Attendees = append(e.Attendees[:idx], e.Attendees[idx+1:]...)
			fmt.Printf("Регистрация участника %s на мероприятие \"%s\" отменена\n", name, e.Title)
			return true
		}
	}
	fmt.Println("Участник не найден")
	return false
}

func (em *EventManager) upcoming() []*Event {
	var now = time.Now()
	var upcoming = make([]*Event, 0)
	for _, e := range em.Events {
		if e.Date.After(now) {
			upcoming = append(upcoming, e)
		}
	}
	fmt.Printf("Будущие мероприятия: %d\n", len(upcoming))
	for _, e := range upcoming {
		fmt.Printf("- %s (%s)\n", e.Title, e.Location)
	}
	return upcoming
}

func main() {
	em := EventManager{}
	date := time.Date(2025, 11, 15, 10, 0, 0, 0, time.UTC)
	event := em.create_event("встреча коллег", "собрание по бизнесу", "онлайн", 10, date)
	event.reg("Олегов Константин")
	event.unreg("Олегов Константин")
	em.upcoming()
}
