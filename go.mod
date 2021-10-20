module daka

go 1.15

require (
	github.com/axgle/mahonia v0.0.0-20180208002826-3358181d7394
	github.com/emersion/go-imap v1.1.0
	github.com/gomarkdown/markdown v0.0.0-20210208175418-bda154fe17d8
	github.com/gorilla/mux v1.8.0
	github.com/tencentcloud/tencentcloud-sdk-go v1.0.104
	github.com/xiezg/glog v0.0.0-20200512024805-77553a7bf27a
	github.com/xiezg/go-jsonify v0.0.0-20200411230712-1b0b52358430
	github.com/xiezg/muggle v0.0.0-20200808060153-865c4e13ebbc
	golang.org/x/net v0.0.0-20201202161906-c7110b5ffcbb
	golang.org/x/text v0.3.6
	gorm.io/driver/mysql v1.0.1
	gorm.io/gorm v1.20.2
)

replace github.com/xiezg/muggle => ../muggle

replace github.com/xiezg/glog => ../glog
