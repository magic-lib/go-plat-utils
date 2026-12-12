package conv

import (
	"database/sql"
	"fmt"
	"github.com/magic-lib/go-plat-utils/cond"
	"github.com/magic-lib/go-plat-utils/conf"
	"google.golang.org/protobuf/types/known/timestamppb"
	"reflect"
	"regexp"
	"strings"
	"time"
)

var timePatternRe = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})Z$`)

// unixSecondsRe 不超过 10 位的整数（可带负号），按秒级时间戳处理
var unixSecondsRe = regexp.MustCompile(`^-?\d{1,10}$`)

// unixMilliRe 11～13 位的整数（可带负号），按毫秒级时间戳处理：
// 11～12 位当秒是 5138 年以后，没有实际意义，当毫秒对应 1970-03 ～ 2001-09-09
var unixMilliRe = regexp.MustCompile(`^-?\d{11,13}$`)

const (
	ShortTimeForm10   = "0102150405"
	ShortTimeForm12   = "060102150405"
	ShortDateForm08   = "20060102"
	ShortMonthForm112 = "2019-12-10T11:18:18.979878"
	ShortMonthForm113 = ShortMonthForm112 + "6"
)

var (
	layoutList = []string{
		"200601",
		"2006-01",
		"20060102150405",
		"2006-1-2 15:04:05",
		"2006/1/2 15:04",
		"02/01/2006",
		"02/1/2006",
		"2006/1/2",
		"02/1/2006 15:04:05",
		"2006/1/02 15:04:05",
		"2006.01",
		"2006/1/02",
		"02-Jan-2006",
		"2-Jan-2006",
		"2006/1/02 15:04:05:00",
		"Jan 02, 2006",
	}
)

// Time 转换为Time
// Deprecated: 该方法已废弃，请使用 conv.Convert[time.Time](v)
func Time(val any) (time.Time, bool) {
	timeRet := time.Time{}
	if val == nil {
		return timeRet, false
	}
	reValue := reflect.ValueOf(val)
	for reValue.Kind() == reflect.Ptr {
		reValue = reValue.Elem()
		if !reValue.IsValid() {
			return timeRet, false
		}
		val = reValue.Interface()
		if val == nil {
			return timeRet, false
		}
		reValue = reflect.ValueOf(val)
	}
	if val == "" {
		return timeRet, false
	}

	// timestamppb.Timestamp 可能按值或指针传入，二者均支持（值场景仅做读取，安全）
	var timestampPb *timestamppb.Timestamp
	switch ts := val.(type) {
	case timestamppb.Timestamp:
		timestampPb = &ts
	case *timestamppb.Timestamp:
		timestampPb = ts
	}
	if timestampPb != nil {
		return timestampToTime(timestampPb)
	}

	if v, ok := val.(time.Time); ok {
		return v, true
	}

	if v, ok := getBySqlNullTime(val); ok {
		return v, true
	}

	valTemp := String(val)
	if timeTemp, ok := toTimeFromString(valTemp); ok {
		return timeTemp, true
	}

	return timeRet, false
}

func timestampToTime(timestamp *timestamppb.Timestamp) (time.Time, bool) {
	if timestamp == nil || !timestamp.IsValid() {
		return time.Time{}, false
	}
	return timestamp.AsTime(), true
}

func toTimeFromNormal(v string) (time.Time, error) {
	tLen := len(v)
	if tLen == 0 {
		return time.Time{}, nil
	} else if tLen == len(ShortDateForm08) {
		return timeParseWithZone(ShortDateForm08, v)
		//return time.ParseInLocation(ShortDateForm08, v, time.Local)
	} else if tLen == len(time.ANSIC) {
		return timeParseWithZone(time.ANSIC, v)
	} else if tLen == len(time.UnixDate) {
		return timeParseWithZone(time.UnixDate, v)
	} else if tLen == len(time.RubyDate) {
		t, err := timeParseWithZone(time.RFC850, v)
		if err != nil {
			t, err = timeParseWithZone(time.RubyDate, v)
		}
		return t, err
	} else if tLen == len(time.RFC822Z) {
		return timeParseWithZone(time.RFC822Z, v)
	} else if tLen == len(time.RFC1123) {
		return timeParseWithZone(time.RFC1123, v)
	} else if tLen == len(time.RFC1123Z) {
		return timeParseWithZone(time.RFC1123Z, v)
	} else if tLen == len(time.RFC3339) {
		return timeParseWithZone(time.RFC3339, v)
	} else if tLen == len(time.RFC3339Nano) {
		return timeParseWithZone(time.RFC3339Nano, v)
	} else if tLen == len("2025-03-28T18:59:24") {
		timeArray := strings.Split(v, "T")
		if len(timeArray) == 2 {
			return timeParseWithZone(time.DateTime, timeArray[0]+" "+timeArray[1])
		}
		timeArray = strings.Split(v, " ")
		if len(timeArray) == 2 {
			return timeParseWithZone(time.DateTime, v)
		}
	}

	return time.Time{}, fmt.Errorf("can not convert to time: %s", v)
}

func toTimeFromString(v string) (time.Time, bool) {
	t, err := toTimeFromNormal(v)
	if err == nil {
		return t, true
	}

	tLen := len(v)

	if tLen == 10 {
		if cond.IsNumeric(v) {
			mcInt, _ := Int64(v)
			t = time.Unix(mcInt, 0)
			err = nil
			return t, true
		}
		t, err = timeParseWithZone(time.DateOnly, v)
	} else if tLen == 19 { //毫秒
		t, err = timeParseWithZone(time.DateTime, v)
		if err != nil {
			t, err = timeParseWithZone(time.RFC822, v)
		}
	} else if tLen == len(ShortMonthForm112) || tLen == len(ShortMonthForm113) { //毫秒
		tempArr := strings.Split(v, ".")
		if len(tempArr) == 2 {
			timeTemp := tempArr[0]
			timeTemp = strings.Replace(timeTemp, "T", " ", 1)
			t, err = timeParseWithZone(time.DateTime, timeTemp)
			//t, err = time.ParseInLocation(fullTimeForm, timeTemp, time.Local)
			if err != nil {
				t, err = timeParseWithZone(time.RFC822, v)
			}
		}
	} else if tLen == len(time.RFC3339) {
		t, err = timeParseWithZone(time.RFC3339, v)
		if err != nil {
			v2 := strings.Replace(v, "Z", "+", 1)
			t, err = timeParseWithZone(time.RFC3339, v2)
		}
	} else {
		if tLen > 19 {
			tempArr := strings.Split(v, ".")
			if len(tempArr) == 2 {
				timeTemp := tempArr[0]
				timeTemp = strings.Replace(timeTemp, "T", " ", 1)
				t, err = timeParseWithZone(time.DateTime, timeTemp)
				if err == nil {
					return t, true
				}
			}
		}
		t, err = timeParseWithZone(time.RFC1123, v)
	}

	if err != nil {
		parsedTime, err := parseTime(v)
		if err == nil {
			return parsedTime, true
		}

		// 秒级时间戳兜底：上面只认刚好 10 位的数字，2001-09-09 之前的时间戳（不足 10 位）
		// 和 1970 年以前的负数时间戳都转不了；放在所有日期格式之后，不影响已能识别的格式
		if unixSecondsRe.MatchString(v) {
			if sec, ok := Int64(v); ok {
				return time.Unix(sec, 0), true
			}
		}
		// 毫秒级时间戳兜底：11～13 位的整数（可带负号）都按毫秒处理，并保留毫秒精度；
		// 原来只认刚好 13 位且截掉了毫秒，2001-09-09 之前（11～12 位）和负数的毫秒时间戳都转不了。
		// 同样放在所有日期格式之后，不影响已能识别的格式（如 20060102150405）
		if unixMilliRe.MatchString(v) {
			if ms, ok := Int64(v); ok {
				return time.UnixMilli(ms), true
			}
		}

		{ //2023-04-14T10:09:00Z
			isFind := timePatternRe.MatchString(v)
			if isFind {
				patternList := timePatternRe.FindAllStringSubmatch(v, -1)
				if len(patternList) == 1 && len(patternList[0]) == 7 {
					v1 := fmt.Sprintf("%s-%s-%sT%s:%s:%s+00:00", patternList[0][1],
						patternList[0][2], patternList[0][3],
						patternList[0][4], patternList[0][5], patternList[0][6])
					return toTimeFromString(v1)
				}
				return t, false
			}
		}
		{
			//units.BytesSize(1610612736)
			//kk, a := time.ParseDuration(v)
			//fmt.Println(kk, a)
		}

		return t, false
	}
	return t, true
}

func parseTime(v string) (time.Time, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, fmt.Errorf("time string is empty")
	}

	var lastErr error
	for _, layout := range layoutList {
		t, err := timeParseWithZone(layout, v) // 显式指定本地时区
		if err == nil {
			return t, nil
		}
		// 记录最后一次错误（便于排查）
		lastErr = fmt.Errorf("layout [%s] parse failed: %w", layout, err)
	}

	return time.Time{}, fmt.Errorf("can not convert to time: %s, last error: %v", v, lastErr)
}

func getBySqlNullTime(src any) (time.Time, bool) {
	if strNull, ok := src.(sql.NullTime); ok {
		if strNull.Valid {
			return strNull.Time, true
		}
		return time.Time{}, true
	}
	return time.Time{}, false
}

// maxNormalYear / maxConfigYear 日期年份的合理范围：超过 5000 年的只认 9999 年这种「永久」配置值
const (
	maxNormalYear = 5000
	maxConfigYear = 9999
)

// timeParseWithZone 统一时区，自动处理默认时区的问题。
// 解析出的年份超过 5000 且不是 9999 时视为解析失败：这类结果基本是把数字时间戳误当成了日期
// （如 61370501 被解析成 6137-05-01），交给后面的格式或时间戳兜底处理
func timeParseWithZone(layout, timeStr string) (time.Time, error) {
	var t time.Time
	var err error
	loc := conf.TimeLocation()
	if loc != nil {
		t, err = time.ParseInLocation(layout, timeStr, loc)
	} else {
		t, err = time.Parse(layout, timeStr)
	}
	if err != nil {
		return t, err
	}
	if year := t.Year(); year > maxNormalYear && year != maxConfigYear {
		return time.Time{}, fmt.Errorf("year %d out of range: %s", year, timeStr)
	}
	return t, nil
}
