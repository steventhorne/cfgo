package cloudflare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/cloudflare/cloudflare-go/v5"
	"github.com/cloudflare/cloudflare-go/v5/dns"
	"github.com/cloudflare/cloudflare-go/v5/zones"
	"github.com/steventhorne/cfgo/util"
)

type recordParam struct {
	ID      string  `json:"id"`
	Type    string  `json:"type"`
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Proxied bool    `json:"proxied"`
	TTL     float64 `json:"ttl"`
}

func GetDNSRecords() (string, error) {
	client, err := getClient()
	if err != nil {
		return "", err
	}

	zoneIter := client.Zones.ListAutoPaging(context.Background(), zones.ZoneListParams{})

	res := make(map[string][]recordParam)
	for zoneIter.Next() {
		z := zoneIter.Current()
		resItem := make([]recordParam, 0)

		dnsIter := client.DNS.Records.ListAutoPaging(context.Background(), dns.RecordListParams{
			ZoneID: cloudflare.F(z.ID),
		})

		for dnsIter.Next() {
			record := dnsIter.Current()
			switch record.Type {
			case dns.RecordResponseTypeA:
				resItem = append(resItem, recordParam{
					ID:      record.ID,
					Type:    string(dns.ARecordTypeA),
					Name:    record.Name,
					Content: record.Content,
					Proxied: record.Proxied,
					TTL:     float64(record.TTL),
				})
			case dns.RecordResponseTypeAAAA:
			case dns.RecordResponseTypeCNAME:
				resItem = append(resItem, recordParam{
					ID:      record.ID,
					Type:    string(dns.ARecordTypeA),
					Name:    record.Name,
					Content: record.Content,
					Proxied: record.Proxied,
					TTL:     float64(record.TTL),
				})
			case dns.RecordResponseTypeMX:
			case dns.RecordResponseTypeNS:
			case dns.RecordResponseTypeOpenpgpkey:
			case dns.RecordResponseTypePTR:
			case dns.RecordResponseTypeTXT:
			case dns.RecordResponseTypeCAA:
			case dns.RecordResponseTypeCERT:
			case dns.RecordResponseTypeDNSKEY:
			case dns.RecordResponseTypeDS:
			case dns.RecordResponseTypeHTTPS:
			case dns.RecordResponseTypeLOC:
			case dns.RecordResponseTypeNAPTR:
			case dns.RecordResponseTypeSMIMEA:
			case dns.RecordResponseTypeSRV:
			case dns.RecordResponseTypeSSHFP:
			case dns.RecordResponseTypeSVCB:
			case dns.RecordResponseTypeTLSA:
			case dns.RecordResponseTypeURI:
			}
			res[z.ID] = resItem
		}
	}

	j, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return "", err
	}

	return string(j), nil
}

func UpdateDNSRecord(recordsJSON []byte, dyndns bool) error {
	ipOverride := ""
	if dyndns {
		conn, err := net.Dial("udp", "8.8.8.8:80")
		if err != nil {
			return err
		}
		defer conn.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()

		ipOverride, err = util.Get(ctx)
		if err != nil {
			return fmt.Errorf("failed to get ip address: %w", err)
		}

		if ipOverride == "" {
			return errors.New("failed to get ip address")
		}

		fmt.Printf("'%s'\n", ipOverride)
	}

	var recordDTOs map[string][]recordParam
	err := json.Unmarshal(recordsJSON, &recordDTOs)
	if err != nil {
		return err
	}

	client, err := getClient()
	if err != nil {
		return err
	}

	for zoneID, putDTOs := range recordDTOs {
		var puts []dns.BatchPutUnionParam
		if ipOverride != "" {
			for _, putDTO := range putDTOs {
				switch putDTO.Type {
				case "A":
					if dyndns {
						putDTO.Content = ipOverride
					}
					puts = append(puts, dns.BatchPutARecordParam{
						ID: cloudflare.F(putDTO.ID),
						ARecordParam: dns.ARecordParam{
							Content: cloudflare.F(putDTO.Content),
							Name:    cloudflare.F(putDTO.Name),
							Proxied: cloudflare.F(putDTO.Proxied),
							TTL:     cloudflare.F(dns.TTL(putDTO.TTL)),
							Type:    cloudflare.F(dns.ARecordTypeA),
						},
					})
				case "CNAME":
					if dyndns {
						putDTO.Content = ipOverride
					}
					puts = append(puts, dns.BatchPutCNAMERecordParam{
						ID: cloudflare.F(putDTO.ID),
						CNAMERecordParam: dns.CNAMERecordParam{
							Content: cloudflare.F(putDTO.Content),
							Name:    cloudflare.F(putDTO.Name),
							Proxied: cloudflare.F(putDTO.Proxied),
							TTL:     cloudflare.F(dns.TTL(putDTO.TTL)),
							Type:    cloudflare.F(dns.CNAMERecordTypeCNAME),
						},
					})
				}
			}
		}

		if len(puts) > 0 {
			_, err = client.DNS.Records.Batch(context.Background(), dns.RecordBatchParams{
				ZoneID: cloudflare.F(zoneID),
				Puts:   cloudflare.F(puts),
			})
			if err != nil {
				return err
			}
			fmt.Printf("batch updated %d records\n", len(puts))
		}
	}

	return nil
}
