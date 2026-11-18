// Copyright 2019 free5GC.org
// SPDX-FileCopyrightText: 2024 Intel Corporation
//
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log         *zap.Logger
	NasLog      *zap.SugaredLogger
	NasMsgLog   *zap.SugaredLogger
	ConvertLog  *zap.SugaredLogger
	SecurityLog *zap.SugaredLogger
	atomicLevel zap.AtomicLevel
)

func init() {
	atomicLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	log = tossilog.NewTossiLogger(atomicLevel)

	NasLog = log.Sugar().With("component", "LIB", "category", "NAS")
	NasMsgLog = log.Sugar().With("component", "NAS", "category", "Message")
	ConvertLog = log.Sugar().With("component", "NAS", "category", "Convert")
	SecurityLog = log.Sugar().With("component", "NAS", "category", "Security")
}

// SetLogLevel: set the log level (panic|fatal|error|warn|info|debug)
func SetLogLevel(level zapcore.Level) {
	NasLog.Infow("Log level set", "level", level)
	atomicLevel.SetLevel(level)
}
