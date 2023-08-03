/*
************************************************************************
# File Name: daily/daily.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-02-23 21:41:57
# Last modified: 2023-08-03 15:18:24
***********************************************************************
*/
package daily

//import "strings"
import (
	"daka/cfg"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/xiezg/glog"
	"github.com/xiezg/go-jsonify/jsonify"
	"github.com/xiezg/muggle/auth"
)

var db *sql.DB

//CREATE TABLE `daily_task` (
//  `id` int(11) NOT NULL AUTO_INCREMENT,
//  `task_msg` text,
//  `ip_addr` char(15) DEFAULT NULL,
//  `task_date` date NOT NULL,
//  PRIMARY KEY (`id`),
//  UNIQUE KEY `task_date` (`task_date`)

//CREATE TABLE `task_detail` (
//  `id` int(11) NOT NULL AUTO_INCREMENT,
//  `task_id` int(11) NOT NULL,
//  `start_time` time DEFAULT NULL,
//  `end_time` time DEFAULT NULL,
//  `task` varchar(128) NOT NULL,
//  `done` int(11) NOT NULL DEFAULT '0',
//  PRIMARY KEY (`id`),
//  KEY `task_id` (`task_id`),
//  CONSTRAINT `task_detail_ibfk_1` FOREIGN KEY (`task_id`) REFERENCES `daily_task` (`id`) ON DELETE CASCADE
//) ENGINE=InnoDB AUTO_INCREMENT=16757 DEFAULT CHARSET=utf8 |

func init() {
	sqlite_db, err := sql.Open("sqlite3", cfg.SqliteDbPath)
	if err != nil {
		log.Fatal(err)
	}

	sqlStmt := `
     CREATE TABLE if not exists daily_task (
       id integer primary key AUTOINCREMENT,
       task_msg text,
       ip_addr text DEFAULT NULL,
       task_date text NOT NULL,
       UNIQUE (task_date)
     );

	 CREATE TABLE task_detail (
       id integer primary key AUTOINCREMENT,
       task_id integer NOT NULL,
       start_time test DEFAULT NULL,
       end_time text DEFAULT NULL,
       task text NOT NULL,
       done integer NOT NULL DEFAULT '0',
       FOREIGN KEY (task_id) REFERENCES daily_task (id) ON DELETE CASCADE
     );`

	_, err = sqlite_db.Exec(sqlStmt)
	fmt.Println("new sqlite table:", err)
	db = sqlite_db

	TaskCreateToday()
}

func TaskCreateToday() {

	next_time := time.Now()
	next_time = time.Date(next_time.Year(), next_time.Month(), next_time.Day(), 0, 0, 0, 0, next_time.Location())
	next_time = next_time.AddDate(0, 0, 1)
	time.AfterFunc(next_time.Sub(time.Now()), TaskCreateToday)

	glog.Infof("start create task, next time:[%v]", next_time)

	todayDate := time.Now().Format("2006-01-02")

	rows, err := db.Query("select * from daily_task where task_date=?", todayDate)
	fmt.Println(err)
	if err != nil {
		return
	}

	defer rows.Close()
	if rows.Next() {
		return
	}

	default_msg := `gantt
dateformat HH:mm
axisFormat %H:%M
title ` + todayDate + `
whole day : crit,done,whole,09:30,22:00
section 上午
上午 : crit,done,am,10:00,12:00
section 中午
中午 : crit,done,rest,after am,120m
section 下午
下午 : crit,done,pm,14:00,22:00`

	if _, err := db.Exec("insert into daily_task (task_msg,task_date)values(?,?)", default_msg, todayDate); err != nil {
		return
	}

	return
}

func getCountFromDB(sql string) (int, error) {

	count := 0
	if err := db.QueryRow(sql).Scan(&count); err != nil {
		return -1, err
	}

	return count, nil
}

// 任务统计
func TaskStat(ctx interface{}, b []byte) (interface{}, error) {

	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	perfix_len := req["perfix_len"]
	top_num := req["top_num"]

	//根据任务内容进行去重后的任务数量
	taskUniqNum, err := getCountFromDB("select count( distinct  task ) as n from task_detail;")
	if err != nil {
		return nil, err
	}

	taskTop, err := TaskTopWithCount(int(perfix_len.(float64)), int(top_num.(float64)))
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"taskUniqNum": taskUniqNum, "taskTop": taskTop}, nil
}

// 根据部分任务名字的数量统计的任务TOP
func TaskTopWithCount(perfix_len int, top_num int) (interface{}, error) {

	rows, err := db.Query("select lower( substr(task,1,?) ) as task_prefix, count(*) as n from task_detail group by(task_prefix) having n > 5 order by n desc limit ?;", perfix_len, top_num)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	return jsonify.JsonifyMap(rows)
}

func TaskList(ctx interface{}, b []byte) (interface{}, error) {

	var sql string
	var req map[string]int64

	if err := json.Unmarshal(b, &req); err != nil {
		return nil, err
	}

	start_id, ok := req["start_id"] //获取一定范围内的任务
	if !ok {
		return nil, errors.New("require set start_id")
	}

	//当指定-1时，则返回年度计划和最新的7天计划
	if start_id == -1 {
		sql = "select * from daily_task where id = -1 union all select * from ( select * from daily_task where id > 0 order by task_date desc limit 7 );"
	} else {
		sql = fmt.Sprintf("select * from daily_task where id > 0 and id <= %v order by task_date desc limit 7;", start_id)
	}

	glog.Infof(sql)
	rows, err := db.Query(sql)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	return jsonify.JsonifyMap(rows)
}

func TaskSetDetail(ctx interface{}, b []byte) (interface{}, error) {

	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	task_id := req["task_id"]

	db.Exec("delete from task_detail where task_id = ?", task_id)

	array := req["task_msg"].([]interface{})

	for i := 0; i < len(array); i++ {
		obj := array[i].(map[string]interface{})

		if _, err := db.Exec("insert into task_detail (task_id, start_time, end_time, task, done) values (?,?,?,?,?)", task_id, obj["start_time"], obj["end_time"], obj["task"], obj["done"]); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

func TaskSet(ctx interface{}, b []byte) (interface{}, error) {

	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	ip := ctx.(*auth.UserCtx).IP

	glog.V(10).Info(ip)
	sql := "update daily_task set task_msg =?, ip_addr=ifnull(?,ip_addr) where id=?"

	if _, err := db.Exec(sql, req["task_msg"], ip, req["task_id"]); err != nil {
		return nil, err
	}

	return nil, nil
}
