package main

import (
	"fmt"
)

type Book struct {
	id       int
	title    string
	author   string
	borrowed bool
}

type Library struct {
	books []*Book
}

func (l *Library) addbook(b *Book) {
	l.books = append(l.books, b)
	fmt.Printf("Книга \"%s\" добавлена в библиотеку\n", b.title)
}

func (l *Library) search_author(auth string) []*Book {
	var matched = make([]*Book, 0)
	for _, b := range l.books {
		if b.author == auth {
			matched = append(matched, b)
		}
	}
	fmt.Printf("По запросу найдено %d книг автора %s\n", len(matched), auth)
	return matched
}

func (l *Library) search_title(title string) []*Book {
	matched := make([]*Book, 0)
	for _, b := range l.books {
		if b.title == title {
			matched = append(matched, b)
		}
	}
	fmt.Printf("По запросу найдено %d книг с названием \"%s\"\n", len(matched), title)
	return matched
}

func (l *Library) borrow_book(id int) bool {
	for _, b := range l.books {
		if b.id == id && !b.borrowed {
			b.borrowed = true
			fmt.Printf("Книга с ID-%d выдана\n", id)
			return true
		}
	}
	fmt.Println("Книга недоступна или не найдена")
	return false
}

func (l *Library) return_book(id int) bool {
	for _, b := range l.books {
		if b.id == id && b.borrowed {
			b.borrowed = false
			fmt.Printf("Книга с ID-%d возвращена\n", id)
			return true
		}
	}
	fmt.Println("Книга не была взята или не найдена")
	return false
}

func main() {
	var library = Library{}
	var book1 = &Book{id: 121, title: "Сказака о царе Салтане", author: "Александр Пушкин"}
	var book2 = &Book{id: 331, title: "Анна Каренина", author: "Лев Толстой"}
	library.addbook(book1)
	library.addbook(book2)
	library.search_author("Александр Пушкин")
	library.search_title("Анна Каренина")
	library.borrow_book(121)
	library.return_book(121)
}
