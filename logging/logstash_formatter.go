package logging

import (
	"github.com/sirupsen/logrus"
)

// Taken from github.com/bshuster-repo/logrus-logstash-hook
// MIT License (MIT)
// Copyright (c) 2016 Boaz Shuster

// Formatter generates json in logstash format.
// Logstash site: http://logstash.net/
type LogstashFormatter struct {
	Type string // if not empty use for logstash type field.

	// TimestampFormat sets the format used for timestamps.
	TimestampFormat string
}

func (f *LogstashFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (f *LogstashFormatter) FormatWithPrefix(entry *logrus.Entry, prefix string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//remove the prefix when sending the fields to logstash

// Otherwise errors are ignored by `encoding/json`
// https://github.com/Sirupsen/logrus/issues/377

// set message field

// set level field

// set type field
