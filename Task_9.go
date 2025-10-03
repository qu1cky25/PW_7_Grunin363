package main

import (
	"fmt"
)

type Employee struct {
	id     int
	name   string
	salary float64
	dept   int
}

type Department struct {
	id        int
	name      string
	employees []*Employee
}

func (d *Department) total_salary() float64 {
	var total_sum = 0.0
	for _, e := range d.employees {
		total_sum += e.salary
	}
	fmt.Printf("Зарплатный фонд отдела %s: %.2f руб\n", d.name, total_sum)
	return total_sum
}

func (d *Department) addemployee(em *Employee) {
	d.employees = append(d.employees, em)
	fmt.Printf("Сотрудник %s добавлен в отдел %s\n", em.name, d.name)
}

func (d *Department) removeemployee(id_em int) {
	for idx, em := range d.employees {
		if em.id == id_em {
			d.employees = append(d.employees[:idx], d.employees[idx+1:]...)
			fmt.Printf("Сотрудник с ID-%d удалён из отдела %s\n", id_em, d.name)
			break
		}
	}
}

func (d *Department) employees_by_dept() []*Employee {
	fmt.Printf("Сотрудники отдела %s:\n", d.name)
	for _, em := range d.employees {
		fmt.Printf("- %s\n", em.name)
	}
	return d.employees
}

func main() {
	var itDept = Department{
		id:        1,
		name:      "it-отдел",
		employees: []*Employee{},
	}

	var employee1 = &Employee{id: 1023, name: "Васильев Василий Васильевич", salary: 100000.0, dept: 1}
	var employee2 = &Employee{id: 1017, name: "Иванова Анастасия Ивановна", salary: 70000.0, dept: 1}

	itDept.addemployee(employee1)
	itDept.addemployee(employee2)
	itDept.total_salary()
	itDept.employees_by_dept()
	itDept.removeemployee(1023)
	itDept.employees_by_dept()
}
