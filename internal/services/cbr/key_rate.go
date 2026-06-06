package cbr

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/beevik/etree"
)

func (c *Client) KeyRate(ctx context.Context) (float64, error) {
	ctx, span := startSpan(ctx, "KeyRate")
	defer span.End()

	to := time.Now()
	from := to.AddDate(0, -6, 0)
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?><soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><KeyRateXML xmlns="http://web.cbr.ru/"><fromDate>%s</fromDate><ToDate>%s</ToDate></KeyRateXML></soap:Body></soap:Envelope>`, from.Format("2006-01-02T15:04:05"), to.Format("2006-01-02T15:04:05"))
	resp, err := c.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "text/xml; charset=utf-8").
		SetHeader("SOAPAction", "http://web.cbr.ru/KeyRateXML").
		SetBody(body).
		Post(c.url)
	if err != nil {
		return 0, err
	}
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(resp.Bytes()); err != nil {
		return 0, err
	}
	for _, el := range doc.FindElements("//*") {
		if strings.EqualFold(el.Tag, "Rate") {
			value := strings.ReplaceAll(strings.TrimSpace(el.Text()), ",", ".")
			if value == "" {
				continue
			}
			rate, err := strconv.ParseFloat(value, 64)
			if err == nil {
				return rate, nil
			}
		}
	}
	return 0, errors.New("key rate not found")
}
