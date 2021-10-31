/*************************************************************************
# File Name: cmbchina.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-10-09 09:25:32
# Last modified: 2021-10-31 18:03:53
************************************************************************/
package email

import (
	"daka/db"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"mime"
	"mime/multipart"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/xiezg/glog"
	"github.com/xiezg/go-jsonify/jsonify"
	"golang.org/x/text/encoding/simplifiedchinese"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var regStatementCycleDate = regexp.MustCompile("([0-9]{4}/[0-9]{2}/[0-9]{2})-([0-9]{4}/[0-9]{2}/[0-9]{2})")

type postRecord struct {
	gorm.Model
	TransDate           string `gorm:"not null;type:varchar(32)" json:"TransDate"`
	PostDate            string `gorm:"not null;type:date" json:"PostDate"`
	Description         string `gorm:"not null;type:varchar(32)" json:"Description"`
	RMBAmount           string `gorm:"not null;type:varchar(32)" json:"RMBAmount"`
	CardNum             string `gorm:"not null;type:varchar(32)" json:"CardNum"`
	CountArea           string `gorm:"not null;type:varchar(32)" json:"CountArea"`
	OriginalTransAmount string `gorm:"not null;type:float;default 0" json:"OriginalTransAmount"`
	Group               uint32
}

type respParse struct {
	StatementCycle string       `json:"StatementCycle"`
	RstList        []postRecord `json:"rst"`
}

func init() {
	dsn := "daka:zQ1V2TvIQ4NUTMzX@tcp(localhost:3306)/daka?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		glog.Fatal(err)
	}

	pull_cmbchina_Email(db, "xzghyd2008@hotmail.com", "xzghyd2009QQ1234")
}

func parseEmailHeader(str string) string {

	dec := new(mime.WordDecoder)

	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		switch charset {
		case "gb2312":
			return simplifiedchinese.GBK.NewDecoder().Reader(input), nil
		case "gb18030":
			return simplifiedchinese.GBK.NewDecoder().Reader(input), nil
		case "gbk":
			return simplifiedchinese.GBK.NewDecoder().Reader(input), nil
		case "utf8":
			return input, nil
		default:
			return nil, fmt.Errorf("unhandled charset %q", charset)
		}
	}

	re := regexp.MustCompile("(?U)=\\?[-A-Za-z0-9]+\\?[BQ]{1}\\?[^?]+\\?=") //(?U) 使用非贪婪模式
	return re.ReplaceAllStringFunc(str, func(str string) string {
		val, err := dec.Decode(str)
		if err != nil {
			glog.Errorf("WordDecoder fails. %v %v", str, err)
			return ""
		}
		return val
	})
}

func GetCmbChinaNextSeqNum(db *gorm.DB) (int, error) {

	var LastMailSeqNum int = 0

	state := db.Debug().Raw("select max(t.`group`) as n from ( select `group` from post_records group by `group`) as t").Scan(&LastMailSeqNum)

	return LastMailSeqNum, state.Error
}

func GetMonthNewCharges(ctx interface{}, b []byte) (interface{}, error) {

	rows, err := db.MyDb.Query("select round( sum(original_trans_amount),2 ) as val, date_format(post_date,'%Y-%m') as x from post_records where original_trans_amount>0 group by x")

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	return jsonify.JsonifyMap(rows)
}

func pull_cmbchina_Email(db *gorm.DB, username, password string) {

	glog.Info("imap login")
	imap_client, err := client.DialTLS("imap-mail.outlook.com:993", nil)
	if err != nil {
		glog.Fatal(err)
	}

	defer imap_client.Logout()

	if err := imap_client.Login(username, password); err != nil {
		glog.Fatal(err)
	}

	sts, err := imap_client.Select("INBOX", true)
	if err != nil {
		glog.Fatal(err)
	}

	db.AutoMigrate(&postRecord{})

	LastMailSeqNum, err := GetCmbChinaNextSeqNum(db)
	if err != nil {
		glog.Fatal(err)
	}

	if uint32(LastMailSeqNum) >= sts.Messages {
		glog.Infof("LastMailSeqNum:%v, Current Mail Num:%v no new mail", LastMailSeqNum, sts.Messages)
		return
	}

	glog.Info(LastMailSeqNum, sts.Messages)
	seqset := new(imap.SeqSet)
	seqset.AddRange(uint32(LastMailSeqNum+1), sts.Messages)

	// Get the whole message body
	section := &imap.BodySectionName{}
	items := []imap.FetchItem{section.FetchItem()}

	messages := make(chan *imap.Message, 10)
	done := make(chan error, 1)
	go func() {
		done <- imap_client.Fetch(seqset, items, messages)
	}()

	for msg := range messages {
		r := msg.GetBody(section)

		//b, _ := ioutil.ReadAll(r)
		//fmt.Println(string(b))
		//continue

		email, err := mail.ReadMessage(r)
		if err != nil {
			glog.Errorf("parse mail fails.%v", err)
			continue
		}

		glog.Infof("msgSeqNum:%v", msg.SeqNum)

		if parseEmailHeader(email.Header.Get("Subject")) == "招商银行信用卡电子账单" && parseEmailHeader(email.Header.Get("From")) == "招商银行信用卡<ccsvc@message.cmbchina.com>" {
			//for key, val := range email.Header {
			//	fmt.Println(key, parseEmailHeader(val[0]))
			//}

			mediaType, params, err := mime.ParseMediaType(email.Header.Get("Content-Type"))
			if err != nil {
				glog.Fatal(err)
			}

			fmt.Println(email.Header.Get("Date"))

			fnBase64 := func(r io.Reader) {
				newR := base64.NewDecoder(base64.StdEncoding, r)

				//b2, _ := ioutil.ReadAll(simplifiedchinese.GBK.NewDecoder().Reader(newR))
				//ioutil.WriteFile("hello.html", b2, 0644)
				////fmt.Println(string(b2))
				//os.Exit(1)

				var rst respParse

				resp, err := PostMsgToNodeJS("http://localhost:42646/cmbchina", "text/html", simplifiedchinese.GBK.NewDecoder().Reader(newR))
				if err != nil {
					glog.Fatal(err)
				}

				b, err := ioutil.ReadAll(resp.Body)
				if err != nil {
					glog.Fatal(err)
				}

				resp.Body.Close()

				if err := json.Unmarshal(b, &rst); err != nil {
					glog.Fatal(err)
				}

				if len(rst.RstList) == 0 {
					return
				}

				if !regStatementCycleDate.MatchString(rst.StatementCycle) {
					glog.Fatalf(" StatementCycle[%s] format match fails", rst.StatementCycle)
				}

				l := regStatementCycleDate.FindStringSubmatch(rst.StatementCycle)

				StatementCycleBegin, _ := time.ParseInLocation("2006/01/02", l[1], time.Local)
				StatementCycleEnd, _ := time.ParseInLocation("2006/01/02", l[2], time.Local)

				for key := range rst.RstList {

					if rst.RstList[key].PostDate[0:2] == StatementCycleBegin.Format("01") {
						rst.RstList[key].PostDate = StatementCycleBegin.Format("2006") + rst.RstList[key].PostDate
					} else if rst.RstList[key].PostDate[0:2] == StatementCycleEnd.Format("01") {
						rst.RstList[key].PostDate = StatementCycleEnd.Format("2006") + rst.RstList[key].PostDate
					} else {
						glog.Fatal("StatementCycle postDate set fails")
					}

					rst.RstList[key].OriginalTransAmount = strings.ReplaceAll(rst.RstList[key].OriginalTransAmount, ",", "")
					if len(rst.RstList[key].OriginalTransAmount) == 0 {
						rst.RstList[key].OriginalTransAmount = "0"
					}

					rst.RstList[key].Group = msg.SeqNum
					fmt.Println(rst.RstList[key])
				}

				db.Create(rst.RstList)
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

					mediaType, _, err := mime.ParseMediaType(p.Header.Get("Content-Type"))
					if err != nil {
						glog.Errorf("NextPart ParseMediaType:%v", err)
					}

					if mediaType == "text/html" {
						fnBase64(p)
					}
				}
			}

		}
	}

	if err := <-done; err != nil {
		glog.Fatal(err)
	}
}
