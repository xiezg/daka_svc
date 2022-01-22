/*************************************************************************
# File Name: todo/todo.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-12-18 20:03:10
# Last modified: 2021-12-20 11:53:12
************************************************************************/
package todo

import (
	"time"

	"daka/db"

	"github.com/xiezg/glog"
)

type ItemStatus int

const (
	Init     ItemStatus = iota //任务创建完成，未启动
	Running                    //任务进心中
	Complate                   //任务按时完成
	Delay                      //任务延期
	Cancel                     //任务被取消
)

type ToDoItem struct {
	Id         int
	ParentId   int
	Content    string
	Status     ItemStatus
	DeadLine   time.Time
	CreateTime time.Time
}

func init() {

	sql_create_table := `create table if not exists todo_list(
		id int auto_increment primary key not null,
		parent_id int default null,
		content varchar(1024) not null,
		status int not null,
		deadline_time timestamp not null,
		create_time timestamp not null default CURRENT_TIMESTAMP,
		last_update_time timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		FOREIGN KEY(parent_id) REFERENCES todo_list(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8`

	if _, err := db.MyDb.Exec(sql_create_table); err != nil {
		glog.Fatal(err)
	}

}
func NewItem() (int, error) {
	return -1, nil
}

func NewSubItem(parent_item_id int) (int, error) {
	return -1, nil

}

func DelayItem(id int) {
}

func ComplateItem(id int) {
}

func ListItem() []ToDoItem {
	return nil
}
