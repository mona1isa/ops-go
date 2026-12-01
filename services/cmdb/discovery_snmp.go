package cmdb

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/zhany/ops-go/models"
)

var (
	oidSysDescr    = ".1.3.6.1.2.1.1.1.0"
	oidSysName     = ".1.3.6.1.2.1.1.5.0"
	oidSysObjectID = ".1.3.6.1.2.1.1.2.0"
)

// mapSysObjectIDToModelType 根据 sysObjectID 前缀推测资产类型（纯函数）
func mapSysObjectIDToModelType(oid string) string {
	oid = strings.TrimSpace(oid)
	switch {
	case strings.HasPrefix(oid, ".1.3.6.1.4.1.9."),
		strings.HasPrefix(oid, ".1.3.6.1.4.1.2011."),
		strings.HasPrefix(oid, ".1.3.6.1.4.1.25506."),
		strings.HasPrefix(oid, ".1.3.6.1.4.1.43."):
		return models.CmdbModelNetwork
	case strings.HasPrefix(oid, ".1.3.6.1.4.1.8072."):
		return models.CmdbModelServer
	default:
		return models.CmdbModelNetwork
	}
}

// DiscoverSNMP 通过 SNMP v2c 查询设备系统信息。
func DiscoverSNMP(targets []string, community string) ([]DiscoveryFinding, error) {
	if strings.TrimSpace(community) == "" {
		return nil, errors.New("SNMP community 不能为空")
	}
	if len(targets) == 0 {
		return nil, errors.New("SNMP 目标不能为空")
	}
	findings := make([]DiscoveryFinding, 0, len(targets))
	errs := []string{}
	for _, target := range targets {
		host := strings.TrimSpace(target)
		if host == "" {
			continue
		}
		// 支持 ip 或 ip:port
		port := 161
		if strings.Contains(host, ":") {
			parts := strings.SplitN(host, ":", 2)
			host = parts[0]
			if n, err := fmt.Sscanf(parts[1], "%d", &port); err != nil || n != 1 {
				errs = append(errs, "非法 SNMP 端口: "+target)
				continue
			}
		}
		client := &gosnmp.GoSNMP{
			Target: host, Port: uint16(port), Community: community,
			Version: gosnmp.Version2c, Timeout: 3 * time.Second,
		}
		if err := client.Connect(); err != nil {
			errs = append(errs, fmt.Sprintf("SNMP 连接 %s 失败: %v", target, err))
			continue
		}
		packet, err := client.Get([]string{oidSysDescr, oidSysName, oidSysObjectID})
		if client.Conn != nil {
			client.Conn.Close()
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("SNMP 查询 %s 失败: %v", target, err))
			continue
		}
		values := map[string]string{}
		for _, variable := range packet.Variables {
			switch variable.Name {
			case oidSysDescr:
				values["sysDescr"] = snmpValueString(variable.Value)
			case oidSysName:
				values["sysName"] = snmpValueString(variable.Value)
			case oidSysObjectID:
				values["sysObjectID"] = snmpValueString(variable.Value)
			}
		}
		name := values["sysName"]
		if name == "" {
			name = "snmp-" + host
		}
		detail := map[string]any{
			"sysDescr": values["sysDescr"], "sysObjectID": values["sysObjectID"],
		}
		findings = append(findings, DiscoveryFinding{
			Ip: host, ModelType: mapSysObjectIDToModelType(values["sysObjectID"]),
			Name: name, Detail: detail,
		})
	}
	return findings, joinDiscoverErrors(errs)
}

func snmpValueString(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return strings.TrimSpace(string(v))
	default:
		return fmt.Sprintf("%v", v)
	}
}
