package cmd

import (
	"fmt"
	"strconv"

	"github.com/wcbing/gotodo/todo"
)

// update的核心逻辑
// 通过Todos的方法实现
func Update(t *todo.Todos, args []string) {
	if len(args) == 0 {
		fmt.Printf("Missing parameter\n\n")
		Help()
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Print("Invalid parameter")
		return
	}
	if id <= 0 || id > len(*t) {
		fmt.Print("ID error!")
		return
	}
	content, category := (*t)[id-1].Content, (*t)[id-1].Category
	var in string
	fmt.Println("(Leave blank will not change)") //提醒一下输入空白是不会改变的

	fmt.Print("Please input the content:")
	fmt.Scanf("%s", &in)
	if in != "" { //这里就是判断空白的地方
		content = in
	}
	fmt.Print("Please input the categoty:")
	fmt.Scanf("%s", &in)
	if in != "" {
		category = in
	}
	//前面其实都是交互
	t.Update(id, content, category) //直接用Todos的方法就好
}
