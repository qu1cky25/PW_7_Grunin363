package main

import (
	"fmt"
)

type event_handler func(data interface{})

type EventBus struct {
	Subs map[string][]event_handler
}

func (event *EventBus) Subscribe(ev string, han event_handler) {
	event.Subs[ev] = append(event.Subs[ev], han)
}

func (event *EventBus) Publish(ev string, data interface{}) {
	for _, h := range event.Subs[ev] {
		go h(data)
	}
}

func main() {
	evbus := EventBus{
		Subs: make(map[string][]event_handler),
	}

	var han = func(data interface{}) {
		fmt.Println("Обработка события:", data)
	}

	evbus.Subscribe("notification", han)
	evbus.Publish("notification", "приветствие")
}
