/*************************************************************************
# File Name: main.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2020-03-08 10:45:57
# Last modified: 2023-10-13 15:54:14
************************************************************************/

package main

import (
	"daka/bigfile"
	"daka/cfg"
	"daka/daily"
	"daka/db"
	"daka/email"
	"daka/knowledge"
	"daka/money"
	"daka/note"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/xiezg/muggle/auth"

	//_ "daka/todo"

	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20190711"
)

func commit_action(ctx interface{}, b []byte) (interface{}, error) {

	uid := 1

	msg := struct {
		ActionType int    `json:"ActionType"`
		CommitTime string `json:"CommitTime"`
		Remarks    string `json:"Remarks"`
	}{}

	if err := json.Unmarshal(b, &msg); err != nil {
		return nil, err
	}

	err := db.TaskCommit(uid, msg.ActionType, msg.CommitTime, msg.Remarks)

	return nil, err
}

func query_action_list(ctx interface{}, b []byte) (interface{}, error) {

	msg := struct {
		CurTime int64 `json:"time"`
	}{}

	if err := json.Unmarshal(b, &msg); err != nil {
		return nil, err
	}

	return db.QueryActionList(time.Unix(msg.CurTime, 0))
}

func send_sms(actionName string, actionTime time.Time) error {

	SecretId := "AKIDMcdS3SAdOtHn49cb4KKBnDWbVAZjMbCe"
	SecretKey := "MVO2RhiU5UeYCbsugEWZMtMgkYBcolTv"
	phoneNum := "+8618710166030"
	templateId := "555667"
	appId := "1400342302"
	sign := "谢振国模板素材"
	param1 := actionName
	param2 := actionTime.Format("15:04:05")

	req := sms.NewSendSmsRequest()
	req.PhoneNumberSet = []*string{&phoneNum}
	req.TemplateID = &templateId
	req.SmsSdkAppid = &appId
	req.Sign = &sign
	req.TemplateParamSet = []*string{&param1, &param2}

	client, err := sms.NewClientWithSecretId(SecretId, SecretKey, "")
	if err != nil {
		return err
	}

	_, err = client.SendSms(req)

	return err
}

func main() {

	//weather.UpdateCityInfo()

	go func() {
		fs := bigfile.NewBigFileServer()
		fs.Start()
	}()

	r := mux.NewRouter()

	r.HandleFunc("/daka/api/login", auth.Login(db.QueryAccountInfo, ""))

	r.HandleFunc("/aibee/api/employee/list", auth.Auth(email.ListEmployee))
	r.HandleFunc("/aibee/api/employee/count", auth.Auth(email.CountEmployee))

	r.HandleFunc("/daka/api/note/list", auth.Auth(note.List))
	r.HandleFunc("/daka/api/note/update", auth.Auth(note.Update))

	r.HandleFunc("/daka/api/daily/dhtmlx/gantt/task", auth.Auth(daily.NewTask))

	r.HandleFunc("/daka/api/daily/task/list", auth.Auth(daily.TaskList))
	r.HandleFunc("/daka/api/daily/task/set", auth.Auth(daily.TaskSet))
	r.HandleFunc("/daka/api/daily/task/detail/set", auth.Auth(daily.TaskSetDetail))
	r.HandleFunc("/daka/api/daily/task/stat", auth.Auth(daily.TaskStat))

	r.HandleFunc("/daka/api/query_action", auth.Auth(query_action_list))
	r.HandleFunc("/daka/api/commit_action", auth.Auth(commit_action))
	r.HandleFunc("/daka/api/knowledge/list", auth.Auth(knowledge.List))
	r.HandleFunc("/daka/api/knowledge/post/new", auth.Auth(knowledge.NewPost))
	r.HandleFunc("/daka/api/knowledge/post/delete", auth.Auth(knowledge.DeletePost))
	r.HandleFunc("/daka/api/knowledge/post/get", auth.Auth(knowledge.GetInnerHtml))
	r.HandleFunc("/daka/api/knowledge/post/update", auth.Auth(knowledge.UpdatePost))
	r.HandleFunc("/daka/api/knowledge/stat", auth.Auth(knowledge.PostStat))

	r.HandleFunc("/money/api/daily/expense/add", auth.Auth(money.DailyExpenseAdd))
	r.HandleFunc("/money/api/daily/expense/list", auth.Auth(money.DailyExpenseList))
	r.HandleFunc("/money/api/month/list", auth.Auth(money.GetMonthNewCharges))

	http.ListenAndServe(cfg.HttpServerAddr, r)
}
