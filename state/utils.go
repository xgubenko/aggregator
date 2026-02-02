package state

import (
	"encoding/json"
	"os"
)

const stateFile = "state.json"

// карта для хранения последнего ID каждого канала
var lastMessageIDs = make(map[string]int)

// loadState загружает lastMessageIDs из файла stateFile
func LoadState() {
	if b, err := os.ReadFile(stateFile); err == nil {
		json.Unmarshal(b, &lastMessageIDs)
	}
}

// saveState сохраняет lastMessageIDs в файл stateFile
func SaveState() {
	b, _ := json.Marshal(lastMessageIDs)
	os.WriteFile(stateFile, b, 0644)
}

func GetMessageIDs() map[string]int {
	return lastMessageIDs
}

func SetMessageIDs(key string, value int) {
	lastMessageIDs[key] = value
}
