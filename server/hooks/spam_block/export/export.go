// Command export takes a read-only snapshot of PMail messages as UTF-8 JSONL.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/Jinnrry/pmail/hooks/spam_block/tools"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

type message struct {
	Version     int      `json:"schema_version"`
	Source      string   `json:"source"`
	ID          string   `json:"source_id"`
	Direction   string   `json:"direction"`
	Subject     string   `json:"subject"`
	Body        string   `json:"body"`
	From        *string  `json:"from_domain"`
	Reply       *string  `json:"reply_to_domain"`
	SentAt      *string  `json:"sent_at"`
	Size        int64    `json:"size"`
	Links       []string `json:"link_domains"`
	Attachments *int     `json:"attachment_count"`
	SPF         *bool    `json:"spf_pass"`
	DKIM        *bool    `json:"dkim_pass"`
}

func passed(v sql.NullInt64) *bool {
	if !v.Valid {
		return nil
	}
	b := v.Int64 == 1
	return &b
}

func readMessage(rows *sql.Rows) (message, error) {
	m := message{Version: 1, Source: "pmail", Direction: "received"}
	var kind int
	var from string
	var reply, plain, markup, attachments sql.NullString
	var spf, dkim sql.NullInt64
	if err := rows.Scan(&m.ID, &kind, &m.Subject, &from, &reply, &plain, &markup, &m.SentAt, &m.Size, &attachments, &spf, &dkim); err != nil {
		return m, err
	}
	m.From = tools.Domain(from)
	var addresses []struct{ EmailAddress string }
	if json.Unmarshal([]byte(reply.String), &addresses) == nil && len(addresses) > 0 {
		m.Reply = tools.Domain(addresses[0].EmailAddress)
	}
	if kind == 1 {
		m.Direction = "sent"
	} else {
		m.SPF = passed(spf)
		m.DKIM = passed(dkim)
	}
	var parts []json.RawMessage
	if attachments.String == "" || json.Unmarshal([]byte(attachments.String), &parts) == nil {
		count := len(parts)
		m.Attachments = &count
	}
	m.Body = tools.MailBody(markup.String, plain.String)
	m.Links = tools.LinkDomains(markup.String + " " + m.Body)
	return m, nil
}

func run(configPath, out string, id int64) (int, error) {
	var cfg struct{ DBType, DBDSN string }
	data, err := os.ReadFile(configPath)
	if err != nil {
		return 0, err
	}
	if json.Unmarshal(data, &cfg) != nil || cfg.DBDSN == "" {
		return 0, errors.New("请检查数据库配置")
	}
	// Application initialization runs migrations. Open a separate, read-only connection.
	if cfg.DBType == "sqlite" {
		path, params, _ := strings.Cut(strings.TrimPrefix(cfg.DBDSN, "file:"), "?")
		query, err := url.ParseQuery(params)
		if err != nil {
			return 0, errors.New("SQLite 参数无效")
		}
		query.Set("mode", "ro")
		cfg.DBDSN = "file:" + path + "?" + query.Encode()
	}
	db, err := sql.Open(cfg.DBType, cfg.DBDSN)
	if err != nil {
		return 0, errors.New("数据库配置错误")
	}
	defer db.Close()
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, errors.New("无法开启只读事务")
	}
	defer tx.Rollback()
	query := "SELECT id,type,subject,from_address,reply_to,text,html,send_date,size,attachments,spf_check,dkim_check FROM email"
	if id > 0 {
		query += " WHERE id=" + strconv.FormatInt(id, 10)
	}
	rows, err := tx.Query(query + " ORDER BY id")
	if err != nil {
		return 0, errors.New("查询 email 失败，请核对表结构和读取权限")
	}
	defer rows.Close()
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return 0, err
	}
	complete := false
	defer func() {
		if !complete {
			f.Close()
			os.Remove(out)
		}
	}()
	enc := json.NewEncoder(f)
	count := 0
	for rows.Next() {
		m, err := readMessage(rows)
		if err != nil {
			return count, fmt.Errorf("第 %d 行读取失败 (%T)", count+1, err)
		}
		if err = enc.Encode(m); err != nil {
			return count, err
		}
		count++
	}
	if rows.Err() != nil {
		return count, errors.New("读取中断")
	}
	if err = f.Close(); err != nil {
		return count, err
	}
	complete = true
	return count, nil
}

func main() {
	configPath := flag.String("config", "config/config.json", "PMail 配置路径")
	out := flag.String("out", "pmail.jsonl", "新建的输出文件")
	flag.Parse()
	var id int64
	if flag.NArg() > 0 {
		var err error
		id, err = strconv.ParseInt(flag.Arg(0), 10, 64)
		if err != nil || id <= 0 || flag.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "可选位置参数为一个正整数邮件 ID")
			os.Exit(2)
		}
	}
	n, err := run(*configPath, *out, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("已导出 %d 封邮件\n", n)
}
