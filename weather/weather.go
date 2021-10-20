/*************************************************************************
# File Name: weather/weather.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2021-07-01 14:48:35
# Last modified: 2021-07-05 19:36:31
************************************************************************/
package weather

import "net"
import "time"
import "encoding/json"
import "io/ioutil"
import "gorm.io/driver/mysql"
import "net/http"
import "gorm.io/gorm"

type CityInfo struct {
	gorm.Model
	CityEn     string `gorm:"type:char(32)" json:"cityEn"`
	CityZh     string `gorm:"type:char(16);index" json:"cityZh"`
	CityId     string `gorm:"type:char(16);uniqueIndex" json:"id"`
	Lat        string `json:"lat" gorm:"type:float(10,6)"`
	Lon        string `json:"lon" gorm:"type:float(10,6)"`
	LeaderEn   string `gorm:"type:char(32)" json:"leaderEn"`
	LeaderZh   string `gorm:"type:char(16);index" json:"leaderZh"`
	ProvinceEn string `gorm:"type:char(32)" json:"provinceEn"`
	ProvinceZh string `gorm:"type:char(16);index" json:"provinceZh"`
}

func (CityInfo) TableName() string {
	return "city_info"
}

func UpdateCityInfo() error {

	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DisableCompression:    true,
	}

	client := &http.Client{Transport: tr, Timeout: time.Second * 10}

	resp, err := client.Get("https://gitee.com/wangjins/weather_api/raw/master/city.json")

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var rst []CityInfo

	if err := json.Unmarshal(body, &rst); err != nil {
		return err
	}

	dsn := "root:@tcp(127.0.0.1:3306)/daka?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	db.Migrator().DropTable(&CityInfo{})
	db.Migrator().CreateTable(&CityInfo{})
	db.Create(rst)

	return nil
}


