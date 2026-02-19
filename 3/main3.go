package main

import (
	"fmt"
)

type StringIntMap struct {
	data map[string]int
}

func InitMap() *StringIntMap {
	return &StringIntMap{data: make(map[string]int)}
}

func (m *StringIntMap) Add(key string, value int) {
	if key == "" {
		return
	}
	if m.data == nil {
		m.data = make(map[string]int)
	}
	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) {
	if key == "" || m.data == nil {
		return
	}
	delete(m.data, key)
}

func (m *StringIntMap) Copy() (map[string]int, error) {
	if m.data == nil {
		return nil, fmt.Errorf("map is empty")
	}
	copiedMap := make(map[string]int, len(m.data))
	for k, v := range m.data {
		copiedMap[k] = v
	}
	return copiedMap, nil
}

func (m *StringIntMap) Exists(key string) (bool, error) {
	if key == "" {
		return false, fmt.Errorf("key is empty")
	}
	if m.data == nil {
		return false, fmt.Errorf("map is empty")
	}
	_, ok := m.data[key]
	return ok, nil
}

func (m *StringIntMap) Get(key string) (int, bool, error) {
	if key == "" {
		return 0, false, fmt.Errorf("key is empty")
	}
	if m.data == nil {
		return 0, false, fmt.Errorf("map is empty")
	}
	v, ok := m.data[key]
	return v, ok, nil
}

func main() {
	fmt.Println("task 3")

	m := InitMap()
	m.Add("one", 1)
	m.Add("two", 2)

	v, ok, err := m.Get("two")
	fmt.Printf("Get two => v=%d ok=%v err=%v\n", v, ok, err)

	exists, err := m.Exists("one")
	fmt.Printf("Exists one => %v err=%v\n", exists, err)

	copyMap, err := m.Copy()
	fmt.Printf("Copy => %v err=%v\n", copyMap, err)

	m.Remove("one")
	exists, err = m.Exists("one")
	fmt.Printf("Exists one after remove => %v err=%v\n", exists, err)
}
