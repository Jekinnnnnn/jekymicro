package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func Post(target string, data map[string]interface{}, header map[string]string, timeout time.Duration) (reply []byte, err error) {
	bytesData, err := json.Marshal(data)
	if err != nil {
		return
	}
	ctx := context.TODO()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(bytesData))
	if len(header) != 0 {
		for k, v := range header {
			req.Header.Add(k, v)
		}
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	reply, err = io.ReadAll(resp.Body)
	return
}

func PostJson(target string, data map[string]interface{}, extraHeader map[string]string, timeout time.Duration) (reply []byte, err error) {
	header := map[string]string{
		"Content-Type": "application/json",
	}
	if len(extraHeader) != 0 {
		for k, v := range extraHeader {
			header[k] = v
		}
	}
	return Post(target, data, header, timeout)
}

func PostWithProtoReply(target string, data map[string]interface{}, timeout time.Duration, reply protoreflect.ProtoMessage) error {
	byteReply, err := PostJson(target, data, nil, timeout)
	if err != nil {
		return err
	}
	err = protojson.Unmarshal(byteReply, reply)
	return err
}

func PostWithJsonReply(target string, data map[string]interface{}, timeout time.Duration, reply interface{}) error {
	byteReply, err := PostJson(target, data, nil, timeout)
	if err != nil {
		return err
	}
	err = json.Unmarshal(byteReply, reply)
	return err
}

func Get(target string, data map[string]interface{}, header map[string]string, timeout time.Duration) (reply []byte, err error) {
	ctx := context.TODO()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return
	}
	for k, v := range header {
		req.Header.Add(k, v)
	}
	params := url.Values{}
	for k, v := range data {
		params.Add(k, fmt.Sprintf("%v", v))
	}
	req.URL.RawQuery = params.Encode()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	reply, err = io.ReadAll(resp.Body)
	return
}

func GetWithProtoReply(target string, data map[string]interface{}, timeout time.Duration, reply protoreflect.ProtoMessage) error {
	replyByte, err := Get(target, data, nil, timeout)
	if err != nil {
		return err
	}
	err = protojson.Unmarshal(replyByte, reply)
	return err
}

func GetWithJsonReply(target string, data map[string]interface{}, header map[string]string, timeout time.Duration, reply interface{}) error {
	replyByte, err := Get(target, data, header, timeout)
	if err != nil {
		return err
	}
	err = json.Unmarshal(replyByte, reply)
	return err
}

func CheckWechatApiResponse(httpResp []byte, resp interface{}) error {
	type WechatError struct {
		ErrCode int32
		ErrMsg  string
	}
	wechatError := WechatError{}
	err := json.Unmarshal(httpResp, &wechatError)
	if err != nil {
		return err
	}
	if wechatError.ErrCode != 0 {
		return fmt.Errorf("wechat api error,errCode=%d,errMsg=%s", wechatError.ErrCode, wechatError.ErrMsg)
	}
	err = json.Unmarshal(httpResp, resp)
	return err
}
