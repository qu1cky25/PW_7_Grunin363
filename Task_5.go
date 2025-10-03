package main

import (
	"fmt"
	"sync"
	"time"
)

type entry struct {
	value interface{}
	ttl   time.Time
}

type Cache struct {
	sync.Mutex
	data map[string]*entry
}

func (c *Cache) Set(key string, value interface{}, d time.Duration) {
	c.Lock()
	defer c.Unlock()
	c.data[key] = &entry{
		value: value,
		ttl:   time.Now().Add(d),
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.Lock()
	defer c.Unlock()
	en, found := c.data[key]
	if !found || en.ttl.Before(time.Now()) {
		return nil, false
	}
	return en.value, true
}

func (c *Cache) Delete(key string) {
	c.Lock()
	defer c.Unlock()
	delete(c.data, key)
}

func main() {
	cache := Cache{
		data: make(map[string]*entry),
	}

	cache.Set("key_test", "value_test", 3*time.Second)
	val, found := cache.Get("key_test")
	if found {
		fmt.Println("получено:", val)
	} else {
		fmt.Println("нет данного элемента")
	}
	time.Sleep(3 * time.Second)
	val, found = cache.Get("key_test")
	if found {
		fmt.Println("получено:", val)
	} else {
		fmt.Println("нет данного элемента.")
	}
}
