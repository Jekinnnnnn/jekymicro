package util

import (
	"fmt"
	pkgAlert "github.com/jekymicro/jekymicro/submodule/pkg/alert"
	"github.com/jekymicro/jekymicro/submodule/pkg/args"
	utilDate "github.com/jekymicro/jekymicro/submodule/pkg/util/date"
)

/*
{
  "msgtype": "markdown",
  "markdown": {
    "content": "**进程 hall-frontend**\n> 时间 : 2006-01-02 15:04:05\n> 信息 : aaa"
  }
}
*/
//"content":"**进程 hall-frontend**\n> 时间 : 2006-01-02 15:04:05\n> 信息 : aaa"
func SendSystemAlertMessage(binName string, content string) {
	title := fmt.Sprintf("**进程 %s**", binName)
	time := utilDate.NowYMDHMSDateString()
	formatContent := fmt.Sprintf("%s\n> 时间 : %s\n> 信息 : %s", title, time, content)
	pkgAlert.SendMarkdownAlertMessage(formatContent)
}

//"content":"**接口 addr/api**\n> 时间 : 2006-01-02 15:04:05\n> 信息 : aaa"
func SendHttpAlertMessage(addr string, api string, content string) {
	title := fmt.Sprintf("**接口 %s/%s**", addr, api)
	time := utilDate.NowYMDHMSDateString()
	formatContent := fmt.Sprintf("%s\n> 时间 : %s\n> 信息 : %s", title, time, content)
	pkgAlert.SendMarkdownAlertMessage(formatContent)
}

//"content":"**服务 serviceName**\n> 时间 : 2006-01-02 15:04:05\n> 信息 : aaa"
func SendServiceAlertMessage(serviceName string, content string) {
	title := fmt.Sprintf("**服务 %s**", serviceName)
	time := utilDate.NowYMDHMSDateString()
	formatContent := fmt.Sprintf("%s\n> 时间 : %s\n> 信息 : %s", title, time, content)
	pkgAlert.SendMarkdownAlertMessage(formatContent)
}

//"content":"**玩家 uid=1,sid=10000**\n> 服务器 : "hall-frontend-grpc"\n> 时间 : 2006-01-02 15:04:05\n> 信息 : aaa"
func SendClientAlertMessage(sid uint64, uid uint64, content string) {
	title := fmt.Sprintf("**玩家 sid=%d,uid=%d**", sid, uid)
	time := utilDate.NowYMDHMSDateString()
	formatContent := fmt.Sprintf("%s\n> 服务器 : %s\n> 时间 : %s\n> 信息 : %s", title, args.Data.GetWorkFolder(), time, content)
	pkgAlert.SendMarkdownAlertMessage(formatContent)
}
