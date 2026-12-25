package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Union struct {
	zonas       []string
	chat, tema  int64
	aTG, aNostr bool
	cual        string
}

var (
	reClave = regexp.MustCompile(`^BRIDGE_\d+$`)
	reUnion = regexp.MustCompile(`^([^<>]+?)\s*(<>|<|>)\s*(-?\d+)(?:/(\d+))?$`)
)

func clavesUnion(v map[string]string) []string {
	return slices.SortedFunc(func(f func(string) bool) {
		for k := range maps.Keys(v) {
			if reClave.MatchString(k) && !f(k) {
				return
			}
		}
	}, func(a, b string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
}

func uniones(v map[string]string) (us []*Union, err error) {
	for _, k := range clavesUnion(v) {
		if v[k] == "" {
			continue
		}
		m := reUnion.FindStringSubmatch(strings.TrimSpace(v[k]))
		if m == nil {
			return nil, fmt.Errorf("%s must look like 6e,6g <> -1001234567890/45", k)
		}
		u := &Union{cual: k, aTG: m[2] != "<", aNostr: m[2] != ">"}
		if u.chat, err = strconv.ParseInt(m[3], 10, 64); err != nil {
			return nil, fmt.Errorf("%s: invalid Telegram group", k)
		}
		if m[4] != "" {
			if u.tema, err = strconv.ParseInt(m[4], 10, 64); err != nil {
				return nil, fmt.Errorf("%s: invalid topic", k)
			}
		}
		for _, z := range lista(strings.ToLower(m[1])) {
			if strings.Trim(z, geo32) != "" || len(z) > 12 {
				return nil, fmt.Errorf("%s: invalid geohash: %s", k, z)
			}
			if slices.Contains(u.zonas, z) {
				continue
			}
			for _, o := range us {
				if slices.Contains(o.zonas, z) {
					return nil, fmt.Errorf("geohash %s is in %s and %s; it can only be in one", z, o.cual, k)
				}
			}
			u.zonas = append(u.zonas, z)
		}
		if len(u.zonas) == 0 {
			return nil, fmt.Errorf("%s has no geohashes", k)
		}
		for _, o := range us {
			if o.chat == u.chat && o.tema == u.tema && o.aNostr && u.aNostr {
				return nil, fmt.Errorf("%s and %s use the same Telegram group; put their geohashes together in one", o.cual, k)
			}
		}
		us = append(us, u)
	}
	return us, nil
}
