package main

import (
	"fmt"
	"time"

	"github.com/hpcloud/tail"
)

func main() {
	filename := "./my.log"
	// 配置tail配置结构体
	config := tail.Config{
		Location: &tail.SeekInfo{
			Offset: 0,
			Whence: 2,
		},
		ReOpen:      true,
		MustExist:   false,
		Poll:        true,
		Pipe:        false,
		Follow:      true,
		MaxLineSize: 0,
		Logger:      nil,
	}
	tails, err := tail.TailFile(filename, config)
	if err != nil {
		fmt.Printf("tail file failed,err is %v\n",err)
		return
	}
	fmt.Println("log Agent is running,listening",filename)
	for line := range tails.Lines {
		fmt.Printf("[%s] 抓到日志：%s\n",time.Now().Format("15:45:45"),line.Text)
	}
}
