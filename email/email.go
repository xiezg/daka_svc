/*************************************************************************
# File Name: email/email.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-07-05 19:37:16
# Last modified: 2022-11-13 16:23:12
************************************************************************/
package email

//经过测试，每一封邮件的seqNum不是固定的，在删除某一个封邮件后，其后面的邮件的SeqNum会发生变化
import (
	"bytes"
	"context"
	"daka/db"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"mime"
	"mime/multipart"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/axgle/mahonia"
	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/xiezg/glog"
	"github.com/xiezg/go-jsonify/jsonify"
	"golang.org/x/net/html"
	"golang.org/x/text/encoding/simplifiedchinese"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type member_info struct {
	gorm.Model
	MsgUid        uint32
	EmailSendTime time.Time //email 收到的时间，用于过滤
	Name          string    `gorm:"not null;type:varchar(32)" json:"姓名"`
	Department    string    `gorm:"not null;type:varchar(256)" json:"部门"`
	Leader        string    `gorm:"not null;type:varchar(32)" json:"汇报线"`
	Xueli         string    `gorm:"not null;type:varchar(256)" json:"学历背景"`
	Work          string    `gorm:"not null;type:varchar(256)" json:"工作背景"`
	Station       string    `gorm:"not null;type:varchar(256)" json:"岗位"`
	AibeeWork     string    `gorm:"not null;type:varchar(256)" json:"Aibee工作内容"`
	EntryTime     time.Time `json:"入职时间"`
}

type pay_info struct {
	gorm.Model
	MsgUid                      uint32    `gorm:"uniqueIndex"`
	EmailSendTime               time.Time //email 收到的时间，用于过滤
	Date                        time.Time
	JiBenGongZiBiaoZhun         string `gorm:"not null;type:float(2)" json:"基本工资标准"`
	YingChuQinDays              string `gorm:"not null;type:int;default:0" json:"应出勤天数"`
	ShiJiChuQinDays             string `gorm:"not null;type:int;default:0" json:"实际出勤天数"`
	RuLiZhiQueQinDays           string `gorm:"not null;type:int;default:0" json:"入离职缺勤天数"`
	ShiJiaDays                  string `gorm:"not null;type:int;default:0" json:"事假天数"`
	BingJiaDays                 string `gorm:"not null;type:int;default:0" json:"病假天数"`
	KuangGongDays               string `gorm:"not null;type:int;default:0" json:"旷工天数"`
	ShengYuNianJiaDays          string `gorm:"not null;type:int;default:0" json:"剩余年假天数"`
	RuLiZhiQueQinKouKuan        string `gorm:"not null;type:float(8,2);default:0" json:"入离职缺勤扣款"`
	ShiJiaKouKuan               string `gorm:"not null;type:float(8,2);default:0" json:"事假扣款"`
	BingJiaKouKuan              string `gorm:"not null;type:float(8,2);default:0" json:"病假扣款"`
	KuangGongKouKuan            string `gorm:"not null;type:float(8,2);default:0" json:"旷工扣款"`
	ShengYuNianJiaZheSuanGongZi string `gorm:"not null;type:float(8,2);default:0" json:"剩余年假折算工资"`
	QianZiFei                   string `gorm:"not null;type:float(8,2);default:0" json:"签字费"`
	ZhuanLiJiangJin             string `gorm:"not null;type:float(8,2);default:0" json:"专利奖金"`
	JiXiaoJiangJin              string `gorm:"not null;type:float(8,2);default:0" json:"绩效奖金"`
	NeiTuiJiangJin              string `gorm:"not null;type:float(8,2);default:0" json:"内推奖金"`
	QiTaJiangJin                string `gorm:"not null;type:float(8,2);default:0" json:"其他奖金"`
	CanBuShiFa                  string `gorm:"not null;type:float(8,2);default:0" json:"餐补实发"`
	TongXunBuTieShiFa           string `gorm:"not null;type:float(8,2);default:0" json:"通讯补贴实发"`
	ZhuFangBuTieShiFa           string `gorm:"not null;type:float(8,2);default:0" json:"住房补贴实发"`
	QiTaBuTie                   string `gorm:"not null;type:float(8,2);default:0" json:"其他补贴"`
	QiTaShuiQianBuKuan          string `gorm:"not null;type:float(8,2);default:0" json:"其他税前补款"`
	QiTaKouKuan                 string `gorm:"not null;type:float(8,2);default:0" json:"其他扣款"`
	YangLaoBaoXianMySelf        string `gorm:"not null;type:float(8,2);default:0" json:"养老保险-个人部分"`
	ShiYeBaoXianMySelf          string `gorm:"not null;type:float(8,2);default:0" json:"失业保险-个人部分"`
	YiLiaoBaoXianMySelf         string `gorm:"not null;type:float(8,2);default:0" json:"医疗保险-个人部分"`
	ZhuFangGongJiJinMySelf      string `gorm:"not null;type:float(8,2);default:0" json:"住房公积金-个人部分"`
	QiTaBaoXianMySelf           string `gorm:"not null;type:float(8,2);default:0" json:"其他保险-个人部分"`
	GongZiXinJinGeShui          string `gorm:"not null;type:float(8,2);default:0" json:"工资薪金个税"`
	JingJiBuChangJin            string `gorm:"not null;type:float(8,2);default:0" json:"经济补偿金"`
	QiTaShuiHouBuKouKuan        string `gorm:"not null;type:float(8,2);default:0" json:"其他税后补/扣款"`
	ShiFaGongZi                 string `gorm:"not null;type:float(8,2);default:0" json:"实发工资"`
	YingFaGongZi                string `gorm:"not null;type:float(8,2);default:0" json:"应发工资"`
	YingShuiGongZi              string `gorm:"not null;type:float(8,2);default:0" json:"应税工资"`
}

//RuzhiByMonth 招聘人数按月份排名
func RuzhiByMonth() (interface{}, error) {

	rows, err := db.MyDb.Query("select count(*) as total, EXTRACT(MONTH FROM entry_time) as month from member_infos group by month order by total desc;")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

//RuzhiByLeader 各个leader招聘人数
func RuzhiByLeader() (interface{}, error) {

	rows, err := db.MyDb.Query("select count(*) as total, leader from member_infos group by leader order by total desc")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

//各个部门的招聘人数
func RuzhiByDepartment() (interface{}, error) {

	rows, err := db.MyDb.Query("select count(*) as total, department from member_infos group by department order by total desc;")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

func CountEmployee(ctx interface{}, b []byte) (interface{}, error) {

	mm := make(map[string]interface{})

	rst, err := RuzhiByDepartment()
	if err != nil {
		return nil, err
	}

	mm["department"] = rst

	rst, err = RuzhiByLeader()
	if err != nil {
		return nil, err
	}

	mm["leader"] = rst

	rst, err = RuzhiByMonth()
	if err != nil {
		return nil, err
	}

	mm["month"] = rst

	return mm, nil
}

func ListEmployee(ctx interface{}, b []byte) (interface{}, error) {

	search := make(map[string]interface{})

	if string(b) != "" {
		if err := json.Unmarshal(b, &search); err != nil {
			return nil, err
		}

		rows, err := db.MyDb.Query("select id, name, department, leader, xueli, work, station, aibee_work, DATEDIFF(NOW(), entry_time) as days,  DATE(entry_time) as ruzhi from member_infos  where CONCAT( name, department, leader, xueli, work, station, aibee_work ) like ?  order by id desc", "%"+search["search"].(string)+"%")

		if err != nil {
			return nil, err
		}

		defer rows.Close()

		return jsonify.JsonifyMap(rows)
	}

	rows, err := db.MyDb.Query("select id, name, department, leader, xueli, work, station, aibee_work, DATEDIFF(NOW(), entry_time) as days,  DATE(entry_time) as ruzhi from member_infos order by id desc")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

func init() {

	return

	PullEmail("zgxie@aibee.com", "xzghyd2008QQ1234")

	go func() {
		c := time.Tick(13 * time.Hour)

		for {
			<-c
			PullEmail("zgxie@aibee.com", "xzghyd2008QQ1234")
		}
	}()
}

type HtmlNodeType html.NodeType

func (w HtmlNodeType) String() string {
	switch html.NodeType(w) {
	case html.ErrorNode:
		return "ErrorNode"
	case html.TextNode:
		return "TextNode"
	case html.DocumentNode:
		return "DocumentNode"
	case html.ElementNode:
		return "ElementNode"
	case html.CommentNode:
		return "CommentNode"
	case html.DoctypeNode:
		return "DoctypeNode"
	case html.RawNode:
		return "RawNode"
	}
	// else return
	return "NOT Defined"
}

func ConvertToStr(src string, srcCode string, tagCode string) string {
	srcCoder := mahonia.NewDecoder(srcCode)
	srcResult := srcCoder.ConvertString(src)
	tagCoder := mahonia.NewDecoder(tagCode)
	_, cdata, _ := tagCoder.Translate([]byte(srcResult), true)
	result := string(cdata)
	return result
}

func GetNextMsgUid(db *gorm.DB) uint32 {

	var LastMailUid uint32 = 0

	err := db.Debug().Raw("select ifnull(max(n),0) as n from ( select max(`msg_uid`) as n from member_infos union all select max(`msg_uid`) as n from pay_infos) t").Scan(&LastMailUid).Error

	if err != nil {
		panic(err)
	}

	return LastMailUid
}

func PullEmail(username, password string) {

	//dsn := "daka:zQ1V2TvIQ4NUTMzX@tcp(localhost:3306)/daka?charset=utf8mb4&parseTime=True&loc=Local"
	dsn := "root@tcp(localhost:3306)/daka?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		glog.Fatal(err)
	}

	db.AutoMigrate(&member_info{})
	db.AutoMigrate(&pay_info{})

	dec := new(mime.WordDecoder)

	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		fmt.Println(charset)
		switch charset {
		case "gb2312":
			return simplifiedchinese.GBK.NewDecoder().Reader(input), nil
		default:
			return nil, fmt.Errorf("unhandled charset %q", charset)
		}
	}

	imap_client, err := client.DialTLS("partner.outlook.cn:993", nil)
	if err != nil {
		glog.Fatal(err)
	}

	defer imap_client.Terminate()

	if err := imap_client.Login(username, password); err != nil {
		glog.Fatal(err)
	}

	if _, err := imap_client.Select("INBOX", true); err != nil {
		glog.Fatal(err)
	}

	beginUid := GetNextMsgUid(db) + 1

	seqset := new(imap.SeqSet)
	seqset.AddRange(beginUid, 0)
	fmt.Println("from uid:", GetNextMsgUid(db)+1)

	//Fetch支持获取邮件消息的消息头、简略信息、完成信息
	//必须使用这个，否则获取不到完整的数据，
	//参考(https://www.rfc-editor.org/rfc/rfc3501.txt)6.4.5.  FETCH Command
	// Get the whole message body
	section := &imap.BodySectionName{Peek: true}

	messages := make(chan *imap.Message, 10)
	done := make(chan error, 1)
	go func() {
		done <- imap_client.UidFetch(seqset, []imap.FetchItem{section.FetchItem()}, messages) //这个messages在Fetch调用完成后，在Fetchz中关闭
	}()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

EOF:
	for {
		select {
		case <-ticker.C:
			fmt.Println(time.Now().Format("15:04:05"), "wait for messages")
		case msg, ok := <-messages:

			if !ok {
				break EOF
			}

			if msg.Uid < beginUid {
				continue
			}

			fmt.Println("msg uid:", msg.Uid)

			if msg.Uid == 31 {
				continue
			}

			r := msg.GetBody(section)

			//b, _ := ioutil.ReadAll(r)
			//fmt.Println(string(b))
			//continue

			email, err := mail.ReadMessage(r)
			if err != nil {
				glog.Errorf("parse mail fails.%v", err)
				continue
			}

			subject := parseEmailHeader(email.Header.Get("Subject"))

			mail_addr_reg := regexp.MustCompile(`<[a-zA-Z0-9]+@[a-zA-Z0-9]+\.[a-zA-Z0-9]+>`)
			email_from := mail_addr_reg.FindString(email.Header.Get("From"))
			email_to := mail_addr_reg.FindString(email.Header.Get("To"))

			if email_to == "<zgxie@aibee.com>" && email_from == "<payroll@aibee.com>" {
				fmt.Println(msg.Uid, subject)
				//proc_pay_info(db, email, msg.Uid)
			} else if email_from == "<hr@aibee.com>" {
				if strings.Contains(subject, "撤回") {
					continue
				}

				if !strings.Contains(subject, "入职介绍") {
					continue
				}

				fmt.Println(msg.Uid, subject)
				proc_member_info(db, email, msg.Uid)
			}
		}
	}

	if err := <-done; err != nil {
		glog.Fatal(err)
	}
}

func proc_pay_info(db *gorm.DB, email *mail.Message, msgUid uint32) {

	//sendDate, err := time.Parse("Mon, 2 Jan 2006 15:04:05 -0700 (MST)", email.Header.Get("Date"))

	//Thu, 10 Dec 2020 18:22:53 +0800
	sendDate, err := time.Parse("Mon, 2 Jan 2006 15:04:05 -0700", email.Header.Get("Date"))
	if err != nil {
		glog.Fatal(err, email.Header.Get("Date"))
	}

	fnBase64 := func(r io.Reader) {
		newR := base64.NewDecoder(base64.StdEncoding, r)

		//b, _ := ioutil.ReadAll(newR)
		//ioutil.WriteFile("hello.html", b, 0644)
		//return

		//rstMap := make(map[string]interface{})
		var rstMap pay_info
		resp, err := PostMsgToNodeJS("http://localhost:42646/parse2", "plain/text", newR)
		if err != nil {
			glog.Fatalf("request node js fails: %v", err)
		}

		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			glog.Fatalf("readbody fails: %v", err)
		}

		resp.Body.Close()

		if err := json.Unmarshal(body, &rstMap); err != nil {
			glog.Fatalf("parse json failed: %v", err)
		}

		rstMap.MsgUid = msgUid
		rstMap.EmailSendTime = sendDate
		rstMap.Date = sendDate

		if err := db.Create(&rstMap).Error; err != nil {
			panic(err)
		}
	}

	mediaType, params, err := mime.ParseMediaType(email.Header.Get("Content-Type"))
	if err != nil {
		glog.Fatal(err)
	}

	if mediaType == "text/html" {
		fnBase64(email.Body)
	} else if strings.HasPrefix(mediaType, "multipart/") {

		//四月份工资条的结构为 multipart/realted
		//第一个multipart为text/html
		//第二个multipart为png，垃圾内容
		mr := multipart.NewReader(email.Body, params["boundary"])

		for {
			p, err := mr.NextPart()
			if err == io.EOF {
				break
			}

			if err != nil {
				glog.Errorf("NextPart fails. err:%v", err)
				continue
			}

			mediaType, _, err := mime.ParseMediaType(p.Header.Get("Content-Type"))

			if err == nil && mediaType == "text/html" {
				fnBase64(p)
			}
		}
	}
}

func proc_member_info(db *gorm.DB, email *mail.Message, msgUid uint32) {

	total_list := make([]member_info, 0)

	mediaType, params, err := mime.ParseMediaType(email.Header.Get("Content-Type"))
	if err != nil {
		glog.Fatal(err)
	}

	sendDate, err := time.Parse("Mon, 2 Jan 2006 15:04:05 -0700", email.Header.Get("Date"))
	if err != nil {
		glog.Fatal(err, email.Header.Get("Date"))
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		mr := multipart.NewReader(email.Body, params["boundary"])
		for {

			p, err := mr.NextPart()
			if err == io.EOF {
				break
			}

			if err != nil {
				glog.Errorf("NextPart fails. err:%v", err)
				continue
			}

			reg := regexp.MustCompile(`text/html; charset="([A-Za-z0-9_-]+)"`)

			if !reg.MatchString(p.Header.Get("Content-Type")) {
				continue
			}

			slurp, err := ioutil.ReadAll(p)
			if err != nil {
				glog.Fatal(err)
			}

			if p.Header.Get("Content-Transfer-Encoding") == "base64" {
				slurp, err = ioutil.ReadAll(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(slurp)))
				if err != nil {
					glog.Fatal(err)
				}
			}

			charset := reg.FindStringSubmatch(p.Header.Get("Content-Type"))[1]

			//gb2312 转换为utf-8
			if charset == "gb2312" {
				slurp, _ = simplifiedchinese.GBK.NewDecoder().Bytes(slurp)
			}

			//ioutil.WriteFile("hello.html", []byte(slurp), 0644)
			//os.Exit(1)

			list := make([]member_info, 0)
			resp, err := PostMsgToNodeJS("http://localhost:42646/parse", "text/html", bytes.NewReader(slurp))
			body, err := ioutil.ReadAll(resp.Body)
			resp.Body.Close()
			json.Unmarshal(body, &list)

			for i := 0; i < len(list); i++ {
				list[i].EntryTime = sendDate
				list[i].MsgUid = msgUid
				list[i].EmailSendTime = sendDate
			}

			total_list = append(total_list, list...)
			if len(total_list) <= 0 {
				panic(fmt.Sprintf("%v: %v", msgUid, "empty result"))
			}
		}
	} else {
		panic(fmt.Sprintf("mediaType:%v", mediaType))
	}

	if err := db.Create(total_list).Error; err != nil {
		panic(err)
	}
}

func PostMsgToNodeJS(url, contentType string, body io.Reader) (resp *http.Response, err error) {

	tr := &http.Transport{
		DisableCompression: false,
	}

	client := &http.Client{Transport: tr}

	req, err := http.NewRequestWithContext(context.Background(), "POST", url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", contentType)

	return client.Do(req)
}
