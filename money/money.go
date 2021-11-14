/*************************************************************************
# File Name: money/money.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-01-31 15:09:39
# Last modified: 2021-11-14 15:43:18
************************************************************************/
package money

import (
	"daka/db"
	"fmt"
	"time"

	"github.com/xiezg/glog"
	"github.com/xiezg/go-jsonify/jsonify"
)

type expense_item_info struct {
	Time   int `json:"time"`
	Price  int `json:"price"`
	Number int `json:"number"`
	Name   int `json:"name"`
}

func init() {

	create_table_sql := "create table if not exists  expense_list( id int auto_increment primary key, name char(255) not null, number float not null, price float not null, time timestamp default CURRENT_TIMESTAMP );"

	if _, err := db.MyDb.Exec(create_table_sql); err != nil {
		glog.Fatalf("create table fails. err:%v", err)
	}
}

func DailyExpenseList(ctx interface{}, b []byte) (interface{}, error) {

	sql := "select name, number, price, time from expense_list order by time"

	rows, err := db.MyDb.Query(sql)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

func DailyExpenseAdd(ctx interface{}, b []byte) (interface{}, error) {
	return nil, nil
}

//func JsonifyMap(rows *sql.Rows) ([]map[string]interface{}, error) {
func GetMonthNewCharges(ctx interface{}, b []byte) (interface{}, error) {

	begin := time.Date(time.Now().Year(), time.January, 1, 0, 0, 0, 0, time.Local)
	end := begin.AddDate(2, 0, 0)
	return getMonthWithCmbChinaCharges(begin, end)
}

func getMonthWithCmbChinaCharges(begin, end time.Time) ([]map[string]interface{}, error) {

	beginMonth := begin.Format("2006-01")
	endMonth := end.Format("2006-01")

	fmt.Println(begin, beginMonth, endMonth)
	rows, err := db.MyDb.Query("select round( sum(original_trans_amount),2 ) as val, date_format(post_date,'%Y-%m') as x from post_records where original_trans_amount>0 group by x having x >=? and x <= ?", beginMonth, endMonth)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	return jsonify.JsonifyMap(rows)
}

//func ExpenseAdd( b []byte)(interface[], error){
//
//    create table if not exists  expense_list( id int auto_increment primary key, name char(255) not null, number float not null, price float not null, time timestamp default CURRENT_TIMESTAMP );
//
//    var info expense_item_info
//    if err := json.Unmarshal(b, &info); err != nil{
//        return nil, err
//    }
//
//    return nil, nil
//}
//
//func Temp_charge_tcard_rules_abnormal(communityId string, obj interface{}) error {
//
//	mm := obj.(map[string]interface{})
//
//	if _, err := MyDb.Exec("insert into `temp_charge_tcard_rules` ( "+
//		"`uniq_id`, "+
//		"`exception_price` )"+
//		" values( 1, ? ) on DUPLICATE key update "+
//		"`exception_price`=values(`exception_price`)",
//		mm["price"]); err != nil {
//		return err
//	}
//
//	return nil
//}
