package alert

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
)

var (
	alertChList     []chan AlertMessage
	messageSequence = uint64(0)
	initOnce        sync.Once
)

type AlertMessage struct {
	Type    string
	Content string
}

func formatMarkdownMessage(content string) map[string]interface{} {
	return map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]interface{}{
			"content": content,
		},
	}
}

func formatTextMessage(content string) map[string]interface{} {
	return map[string]interface{}{
		"msgtype": "text",
		"text": map[string]interface{}{
			"content": content,
		},
	}
}

func sendAlertMessage(URL string, msgType string, content string) {
	if URL == "" {
		return
	}
	var data = map[string]interface{}{}
	switch msgType {
	case "text":
		data = formatTextMessage(content)
	case "markdown":
		data = formatMarkdownMessage(content)
	default:
		return
	}

	bytesData, err := json.Marshal(data)
	if err != nil {
		return
	}
	req, err := http.NewRequest("POST", URL, bytes.NewReader(bytesData))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	_, _ = client.Do(req)
}

func NewAlarm(webhookURL string, wg *sync.WaitGroup) chan AlertMessage {
	alertChan := make(chan AlertMessage, 64)
	go func() {
		defer func() {
			wg.Done()
		}()
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, []os.Signal{
			syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGKILL,
		}...)
		for {
			select {
			case <-ch:
				leftAlertMsgCnt := len(alertChan)
				for i := 0; i < leftAlertMsgCnt; i++ {
					alertMessage := <-alertChan
					sendAlertMessage(webhookURL, alertMessage.Type, alertMessage.Content)
				}
				close(alertChan)
				return
			case alertMessage := <-alertChan:
				sendAlertMessage(webhookURL, alertMessage.Type, alertMessage.Content)
			}
		}
	}()
	return alertChan
}

func InitAlarm(webhookURL string, cnt int, wg *sync.WaitGroup) {
	initOnce.Do(func() {
		alertChList = make([]chan AlertMessage, cnt)
		wg.Add(cnt)
		for i := 0; i < cnt; i++ {
			newAlarm := NewAlarm(webhookURL, wg)
			alertChList[i] = newAlarm
		}
	})
}

func PackTextAlertMessage(content string) AlertMessage {
	return AlertMessage{
		Type:    "text",
		Content: content,
	}
}

func PackMarkdownAlertMessage(content string) AlertMessage {
	return AlertMessage{
		Type:    "markdown",
		Content: content,
	}
}

func SendTextAlertMessage(content string) {
	defer func() {
		if recoverErr := recover(); recoverErr != nil {
			return
		}
	}()
	senderCnt := len(alertChList)
	if senderCnt == 0 {
		return
	}
	seq := atomic.AddUint64(&messageSequence, 1)
	ch := alertChList[seq%uint64(senderCnt)]
	if ch == nil {
		return
	}
	ch <- PackTextAlertMessage(content)
}

func SendMarkdownAlertMessage(content string) {
	defer func() {
		if recoverErr := recover(); recoverErr != nil {
			return
		}
	}()
	senderCnt := len(alertChList)
	if senderCnt == 0 {
		return
	}
	seq := atomic.AddUint64(&messageSequence, 1)
	ch := alertChList[seq%uint64(senderCnt)]
	if ch == nil {
		return
	}
	ch <- PackMarkdownAlertMessage(content)
}
