package main

import (
    "fmt"
)

var ArraySize = 7  // Изменил на var чтобы можно было менять
var count int = 0

// HashTable структура для хеш-таблицы
type HashTable struct {
    array []*bucket  // Изменил на слайс
}

// bucket структура, представляющая список для разрешения коллизий
type bucket struct {
    head *bucketNode
}

// bucketNode структура узла в списке
type bucketNode struct {
    key   string
    value int
    next  *bucketNode
}

// Insert добавляет пару ключ-значение в хеш-таблицу
func (h *HashTable) Insert(key string, value int) {
    // Проверяем load factor (> 0.7)
    if count >= ArraySize * 7 / 10 {
        h.rehash()
    }

    index := hash(key)
    h.array[index].insert(key, value)
}

// rehash увеличивает таблицу и переносит элементы
func (h *HashTable) rehash() {
    fmt.Printf("Rehashing: size %d -> %d\n", ArraySize, ArraySize*2)
    
    oldArray := h.array
    oldSize := ArraySize
    
    // Увеличиваем размер
    ArraySize = oldSize * 2
    count = 0
    
    // Создаем новый массив
    h.array = make([]*bucket, ArraySize)
    for i := range h.array {
        h.array[i] = &bucket{}
    }
    
    // Переносим элементы по частям (bucket за bucket)
    for i := 0; i < oldSize; i++ {
        currNode := oldArray[i].head
        for currNode != nil {
            // Вставляем в новую таблицу
            newIndex := hash(currNode.key)
            h.array[newIndex].insert(currNode.key, currNode.value)
            currNode = currNode.next
        }
    }
}

// Search возвращает значение по ключу в хеш-таблице
func (h *HashTable) Search(key string) (int, bool) {
    index := hash(key)
    return h.array[index].search(key)
}

// Delete удаляет элемент по ключу из хеш-таблицы
func (h *HashTable) Delete(key string) {
    index := hash(key)
    if h.array[index].delete(key) {
        count--
    }
}

// hash простая хеш-функция
func hash(key string) int {
    sum := 0
    for _, v := range key {
        sum += int(v)
    }
    return sum % ArraySize
}

// insert добавляет элемент в список
func (b *bucket) insert(key string, value int) {
    if !b.searchKey(key) {
        newNode := &bucketNode{key: key, value: value}
        newNode.next = b.head
        b.head = newNode
        count++
    } else {
        // Обновляем значение, если ключ уже существует
        currNode := b.head
        for currNode.key != key {
            currNode = currNode.next
        }
        currNode.value = value
    }
}

// searchKey проверяет существование ключа
func (b *bucket) searchKey(key string) bool {
    currNode := b.head
    for currNode != nil {
        if currNode.key == key {
            return true
        }
        currNode = currNode.next
    }
    return false
}

// search ищет ключ в списке
func (b *bucket) search(key string) (int, bool) {
    currNode := b.head
    for currNode != nil {
        if currNode.key == key {
            return currNode.value, true
        }
        currNode = currNode.next
    }
    return 0, false
}

// delete удаляет ключ из списка
func (b *bucket) delete(key string) bool {
    if b.head == nil {
        return false
    }
    if b.head.key == key {
        b.head = b.head.next
        return true
    }
    prevNode := b.head
    for prevNode.next != nil && prevNode.next.key != key {
        prevNode = prevNode.next
    }
    if prevNode.next != nil {
        prevNode.next = prevNode.next.next
        return true
    }
    return false
}

func main() {
    hashTable := &HashTable{}
    hashTable.array = make([]*bucket, ArraySize)
    for i := range hashTable.array {
        hashTable.array[i] = &bucket{}
    }

    fmt.Println("Hash Table Created")
    
    // Тестируем с большим количеством данных
    keys := []string{"name", "age", "city", "country", "phone", "email", "address", "zip", "state", "code"}
    for i, key := range keys {
        hashTable.Insert(key, i*100)
        fmt.Printf("Inserted %s, count=%d, size=%d\n", key, count, ArraySize)
    }
    
    fmt.Println("\nSearching:")
    val1, found1 := hashTable.Search("name")
    fmt.Println("name:", val1, found1)
    val2, found2 := hashTable.Search("age")
    fmt.Println("age:", val2, found2)

    hashTable.Delete("name")
    val3, found3 := hashTable.Search("name")
    fmt.Println("After delete name:", val3, found3)
}
