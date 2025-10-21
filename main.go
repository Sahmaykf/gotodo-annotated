package main

import (
	"fmt"
	"os"

	"github.com/wcbing/gotodo/cmd"
	"github.com/wcbing/gotodo/store"
	"github.com/wcbing/gotodo/todo"
)

func main() {

	var t = &todo.Todos{} //构造一个todo对象
	store.Restore(t)
	/*
		代码标注：
		这是一个todo软件 包含了六个指令
		-l, list
		-a, add
		-u, update
		-m, markup
		-d, delete
		-h, --help help
		分别对应cmd包里六个文件。
	*/
	//os.Args[0]表示启动该程序时的命令名/可执行文件路径
	//os.Args[1:]表示命令行输入后的参数列表
	if len(os.Args) == 1 { //说明命令行输入为空 传nil
		cmd.List(t, nil)
	} else {
		switch os.Args[1] {
		case "-h":
			fallthrough
		case "--help":
			fallthrough //fallthrough能够顺延下一个 使得-h --help help三个指令执行统一函数
		case "help":
			cmd.Help() //调用cmd包里的help函数
		case "-l":
			fallthrough //以下同理
		case "list":
			cmd.List(t, os.Args[2:])
			//List传入的参数为一个todo对象和string 这里的os.Args[2:]也就是usage里标的[category]种类
		case "-a":
			fallthrough
		case "add":
			cmd.Add(t, os.Args[2:])
			//这里的os.Args[2:]是todo的content和category 新增一个todo list并标注类型
		case "-u":
			fallthrough
		case "update":
			cmd.Update(t, os.Args[2:]) //更新某个todo的内容
		case "-m":
			fallthrough
		case "markup":
			cmd.Markup(t, os.Args[2:]) //标记是否完成该todo 用id标识某个todo
		case "-d":
			fallthrough
		case "delete":
			cmd.Delete(t, os.Args[2:]) //删除某个todo /all可以清除全部
		default:
			fmt.Println("Invalid parameter") //指令未在支持范围内 为invalid（不合法）输入
			fmt.Println()
			cmd.Help() //help让用户查看指令使用方法
		}
	}
	store.Store(t) //store保存
}
