package main

import (
	"fmt"
	"time"
)

type Guest struct {
	name string
}

type Room struct {
	number    int
	type_room string
	rate      float64
	occupied  bool
}

type Reservation struct {
	guest     *Guest
	check_in  time.Time
	check_out time.Time
	room      *Room
}

type Hotel struct {
	rooms []*Room
}

func (h *Hotel) available(num int) bool {
	for _, r := range h.rooms {
		if r.number == num && !r.occupied {
			fmt.Printf("Комната номер %d доступна\n", num)
			return true
		}
	}
	fmt.Printf("Комната номер %d занята или не существует\n", num)
	return false
}

func (h *Hotel) reserve(guest *Guest, num int, checkIn, checkOut time.Time) (*Reservation, error) {
	for _, r := range h.rooms {
		if r.number == num && !r.occupied {
			r.occupied = true
			var reserv = &Reservation{guest: guest, check_in: checkIn, check_out: checkOut, room: r}
			fmt.Printf("Комната номер %d забронирована для гостя %s\n", num, guest.name)
			return reserv, nil
		}
	}
	return nil, fmt.Errorf("комната номер %d недоступна", num)
}

func (res *Reservation) cal_cost() float64 {
	var days = res.check_out.Sub(res.check_in).Hours() / 24
	var cost = days * res.room.rate
	fmt.Printf("Стоимость проживания: %.2f рублей\n", cost)
	return cost
}

func main() {
	var hotel = Hotel{
		rooms: []*Room{{number: 112, type_room: "ВИП-комната", rate: 5000.0}},
	}

	var guest = Guest{name: "Васильев Василий Васильевич"}
	var in = time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	var out = time.Date(2025, 10, 5, 0, 0, 0, 0, time.UTC)

	hotel.available(101)
	reservation, _ := hotel.reserve(&guest, 101, in, out)
	reservation.cal_cost()
}
