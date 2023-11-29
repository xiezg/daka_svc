/*
************************************************************************
# File Name: cfg/ini.go
# Author: xiezg
# Mail: xzghyd2008@hotmail.com
# Created Time: 2022-11-13 15:25:32
# Last modified: 2023-10-11 12:05:34
***********************************************************************
*/
package cfg

import (
	"fmt"
	"os"

	"gopkg.in/ini.v1"
)

var SqliteDbPath string
var HttpServerAddr string

// var MySQLHost, MySQLUserName, MySQLPassword string
// var MySQLPort int
var UserInfoName, UserInfoPassword string

var IndexFilePath, DataFilePath string

func init() {
	iniPath := os.Getenv("INI_PATH")
	if iniPath == "" {
		iniPath = "./my.ini"
	}

	cfg, err := ini.Load(iniPath)
	if err != nil {
		fmt.Printf("Fail to read file: %v", err)
		os.Exit(1)
	}

	SqliteDbPath = cfg.Section("sqlite").Key("db_path").MustString("./foo.db")
	HttpServerAddr = cfg.Section("network").Key("addr").MustString("0.0.0.0:8081")

	//MySQLHost = cfg.Section("mysql").Key("host").String()
	//MySQLPort = cfg.Section("mysql").Key("port").MustInt(3306)
	//MySQLUserName = cfg.Section("mysql").Key("user").String()
	//MySQLPassword = cfg.Section("mysql").Key("password").String()

	UserInfoName = cfg.Section("userInfo").Key("user").String()
	UserInfoPassword = cfg.Section("userInfo").Key("password").String()

	IndexFilePath = cfg.Section("filesystem").Key("index_file_path").String()
	DataFilePath = cfg.Section("filesystem").Key("data_file_path").String()
}
