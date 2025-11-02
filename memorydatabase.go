package main

import "sync"

type MemoryDatabase struct {
	dictByCode map[string]string
	dictByURL  map[string]string
	lock       sync.RWMutex
}

func NewDatabase() *MemoryDatabase {
	return &MemoryDatabase{
		dictByCode: make(map[string]string),
		dictByURL:  make(map[string]string),
	}
}

func (db *MemoryDatabase) Set(code string, url string) {
	db.lock.Lock()
	defer db.lock.Unlock()

	db.dictByCode[code] = url
	db.dictByURL[url] = code
}

func (db *MemoryDatabase) GetByCode(code string) (string, bool) {
	db.lock.RLock()
	defer db.lock.RUnlock()

	value, exists := db.dictByCode[code]
	return value, exists
}

func (db *MemoryDatabase) GetByURL(url string) (string, bool) {
	db.lock.RLock()
	defer db.lock.RUnlock()

	value, exists := db.dictByURL[url]
	return value, exists
}
