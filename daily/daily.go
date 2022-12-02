/*************************************************************************
# File Name: daily/daily.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-02-23 21:41:57
# Last modified: 2022-12-02 11:38:04
************************************************************************/
package daily

//import "strings"
import (
	"daka/db"
	"encoding/json"
	"fmt"
	"time"

	"github.com/xiezg/glog"
	"github.com/xiezg/go-jsonify/jsonify"
	"github.com/xiezg/muggle/auth"
)

//import "github.com/hankcs/gohanlp/hanlp"

func init() {

	TaskCreateToday()
}

func ParseKeyword() {

	var target string

	//HanLP := hanlp.HanLPClient(hanlp.WithAuth(""),hanlp.WithLanguage("zh")) // auth不填则匿名，zh中文，mul多语种
	rows, err := db.MyDb.Query("select task_msg from daily_task")
	if err != nil {
		return
	}

	defer rows.Close()

	for rows.Next() {
		var msg string
		if err := rows.Scan(&msg); err != nil {
			return
		}

		target = target + msg

		//fmt.Println( HanLP.Parse(msg) )
	}
}

func TaskCreateToday() {

	next_time := time.Now()
	next_time = time.Date(next_time.Year(), next_time.Month(), next_time.Day(), 0, 0, 0, 0, next_time.Location())
	next_time = next_time.AddDate(0, 0, 1)
	time.AfterFunc(next_time.Sub(time.Now()), TaskCreateToday)

	glog.Infof("start create task, next time:[%v]", next_time)

	todayDate := time.Now().Format("2006-01-02")

	rows, err := db.MyDb.Query("select * from daily_task where task_date=?", todayDate)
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

	if _, err := db.MyDb.Exec("insert into daily_task (task_msg,task_date)values(?,?)", default_msg, todayDate); err != nil {
		return
	}

	return
}

func TaskList(ctx interface{}, b []byte) (interface{}, error) {

	sql := "select * from daily_task order by task_date desc limit 30"

	var req map[string]int64

	if b != nil && json.Unmarshal(b, &req) == nil {

		task_id, ok := req["task_id"]
		if ok {
			sql = fmt.Sprintf("select * from daily_task where id=%v", task_id)
		} else {
			start_id := req["start_id"]
			wheresql := ""

			if start_id >= 0 {
				wheresql = fmt.Sprintf("where id <= %v", start_id)
			}

			sql = fmt.Sprintf("select * from daily_task %s order by task_date desc limit 7", wheresql)
		}
	}

	rows, err := db.MyDb.Query(sql)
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

	db.MyDb.Exec("delete from task_detail where task_id = ?", task_id)

	array := req["task_msg"].([]interface{})

	for i := 0; i < len(array); i++ {
		obj := array[i].(map[string]interface{})

		if _, err := db.MyDb.Exec("insert into task_detail (task_id, start_time, end_time, task, done)value(?,?,?,?,?)", task_id, obj["start_time"], obj["end_time"], obj["task"], obj["done"]); err != nil {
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

	if _, err := db.MyDb.Exec(sql, req["task_msg"], ip, req["task_id"]); err != nil {
		return nil, err
	}

	return nil, nil
}
