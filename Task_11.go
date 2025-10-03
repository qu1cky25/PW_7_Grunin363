package main

import (
	"fmt"
)

type ContactInfo struct {
	name    string
	surname string
	phone   string
	email   string
}

type Contact struct {
	id      int
	details *ContactInfo
}

type ContactManager struct {
	contacts []*Contact
}

func (cm *ContactManager) addcontact(i *ContactInfo) {
	var _id = len(cm.contacts) + 1
	contact := &Contact{id: _id, details: i}
	cm.contacts = append(cm.contacts, contact)
	fmt.Printf("Контакт %s %s добавлен\n", i.name, i.surname)
}

func (cm *ContactManager) removecontact(id int) {
	for idx, c := range cm.contacts {
		if c.id == id {
			cm.contacts = append(cm.contacts[:idx], cm.contacts[idx+1:]...)
			fmt.Printf("Контакт с ID-%d удалён\n", id)
			break
		}
	}
}

func (cm *ContactManager) getcontact(_id int) *Contact {
	for _, c := range cm.contacts {
		if c.id == _id {
			fmt.Printf("Данные контакта с ID-%d: %s %s\n", _id, c.details.name, c.details.surname)
			return c
		}
	}
	fmt.Println("Контакт не найден")
	return nil
}

func main() {
	var contact1 = &ContactInfo{name: "Дмитрий", surname: "Ильин", phone: "+7999123345", email: "test1@gmail.com"}
	var contact2 = &ContactInfo{name: "Евгений", surname: "Иванов", phone: "+7123456788", email: "test2@gmail.com"}

	var cm = ContactManager{}
	cm.addcontact(contact1)
	cm.addcontact(contact2)
	cm.getcontact(1)
	cm.removecontact(2)
}
