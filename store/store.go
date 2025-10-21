package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wcbing/gotodo/todo"
)

// 这个文件主要用于保存修改之类的（猜测
var homeDir, _ = os.UserHomeDir()
var fpath = filepath.Join(homeDir, ".config/gotodo/")
var file = filepath.Join(homeDir, ".config/gotodo/data.json")

func Store(t *todo.Todos) bool {
	data, err := json.Marshal(t) //把数据json序列化
	if err != nil {
		fmt.Print(err)
		return false
	}
	if _, err = os.Stat(fpath); os.IsNotExist(err) {
		if err = os.Mkdir(fpath, 0755); err != nil {
			fmt.Print(err)
			return false
		}
	}
	if _, err = os.Stat(file); os.IsNotExist(err) {
		if _, err = os.Create(file); err != nil {
			fmt.Print(err)
			return false
		}
	}
	//这里大概读懂了 根据路径创建一个文件放进去 把数据本地存储起来
	if os.WriteFile(file, data, 0666) != nil {
		fmt.Print(err)
		return false
	}
	return true
}

// 这里就是把本地的文件提取出来
func Restore(t *todo.Todos) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Print(err)
		fmt.Printf("\nWill create data file in %s\n", file)
		return false
	}
	err = json.Unmarshal(data, t) //反序列化
	if err != nil {
		fmt.Print(err)
		return false
	}
	return true
}

//所以逻辑就很明确了 根据main.go里的文件 run的时候先restore本地存档 执行完毕的时候自动store
