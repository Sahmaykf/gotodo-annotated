package todo

import (
	"errors"
	"fmt"
	"time"
)

//这里是一个todo的包
//创建了一个Todos 和 item类型
//实现了Todos的各种方法供cmd包调用

type item struct {
	ID       int        //id
	Done     bool       //状态
	Content  string     //内容
	Category string     //种类
	CreatAt  time.Time  //创建时间
	DoneAt   *time.Time //完成时间
}

type Todos []item

// todos是一个item切片 表示多个todo的集合
func (t *Todos) Add(content string, category string) { //在Todos里新增一个todo
	todo := item{ //初始化
		ID:       len(*t) + 1, //切片下标作为id
		Done:     false,
		Content:  content,
		Category: category,
		CreatAt:  time.Now(), //以当前时间为创建时间
		DoneAt:   nil,
	}
	*t = append(*t, todo) //新增一个进入切片

}

func (t *Todos) ListbyID(id int) { //找到某个id的todo内容 id对应放在切片里的下标
	a := (*t)[id]
	if a.Done {
		fmt.Printf("│%3d│☑️│%30s│%8s│%.10s│%.10s│\n", a.ID, a.Content, a.Category, a.CreatAt, a.DoneAt)
	} else {
		fmt.Printf("│%3d│⬜│%30s│%8s│%.10s│          │\n", a.ID, a.Content, a.Category, a.CreatAt)
	}
}

func (t *Todos) Delete(id int) error {
	if id <= 0 || id > len(*t) {
		return errors.New("ID error")
	}
	for i := id; i < len(*t); i++ { //删除的时候避免空间浪费 所以做法是把id后的元素整体向前移一格
		(*t)[i].ID = i
	}
	*t = append((*t)[:id-1], (*t)[id:]...) //把最后一格去掉
	//这里如果用个mysql实现CRUD可能更好吧 不过考虑到最简化的demo 这样也可以
	return nil
}

func (t *Todos) Update(id int, content string, category string) error { //更新某个todo的内容与种类
	if id <= 0 || id > len(*t) {
		return errors.New("ID error")
	}
	(*t)[id-1].Content = content
	(*t)[id-1].Category = category
	//用切片下标的好处就是随机访问效率非常高
	return nil
}

func (t *Todos) Markup(id int, state bool) error { //更新状态
	if id <= 0 || id > len(*t) {
		return errors.New("ID error")
	}
	(*t)[id-1].Done = state
	if state {
		now := time.Now()
		(*t)[id-1].DoneAt = &now //记录完成时间
	} else {
		(*t)[id-1].DoneAt = nil
	}
	return nil
}

/*
if id <= 0 || id > len(*t) {
	return errors.New("ID error")
}
	这个其实就是如果没找到对应id就会打印id error
*/
