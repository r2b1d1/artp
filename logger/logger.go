package logger

import (
    "fmt"
    "log"
    "time"
    "os"
    "runtime"
    "path"
    "gopkg.in/natefinch/lumberjack.v2"
    "github.com/r2b1d1/gh-release/config"
)

const (
    BLACK = "\x1b[30m"
    RED = "\x1b[31m"
    GREEN = "\x1b[32m"
    YELLOW = "\x1b[33m"
    BLUE = "\x1b[34m"
    BOLD = "\x1b[1m"
    RESET = "\x1b[0m"
)

var maxLevel = 4
var currentLevel = 1
var fileLogger *log.Logger
var logToFile = false

func color(lvl int, msg string) string {
    c := map[int]string {
        0: BOLD + RED,
        1: RED,
        2: YELLOW,
        3: GREEN,
        4: BLUE,
    }

    return c[lvl] + msg + RESET
}

func printl(level int, format string, a ...interface{}) {
    text := map[int]string {
        0: "CRITICAL",
        1: "ERROR",
        2: "WARNING",
        3: "INFO",
        4: "DEBUG",
    }

    if level > maxLevel || level > currentLevel {
        return
    }

    now := time.Now().Format("2006/01/02 - 15:04:05")

    msg := fmt.Sprintf(format, a...)

    bin := ""
    binPath, err := os.Executable()
    if err == nil {
        bin = fmt.Sprintf("[%s] ", path.Base(binPath))
    }
    fileInfo := ""
    _, file, no, ok := runtime.Caller(2)
    if (ok) {
        fileInfo = fmt.Sprintf("%s:%d", path.Base(file), no)
    }

    log.SetFlags(0)
    log.SetPrefix(bin + now + " " + BOLD + text[level] + RESET + " " + fileInfo + ": ")
    log.Print(color(level, msg))
    if logToFile {
        fileLogger.SetPrefix(bin + now + " " + text[level] + " " + fileInfo + ": ")
        fileLogger.Println(msg)
    }
}

func Debug(format string, a ...interface{}) {
    printl(4, format, a...)
}

func Info(format string, a ...interface{}) {
    printl(3, format, a...)
}

func Warning(format string, a ...interface{}) {
    printl(2, format, a...)
}

func Error(format string, a ...interface{}) {
    printl(1, format, a...)
}

func Critical(format string, a ...interface{}) {
    printl(0, format, a...)
}

func Setup(conf config.Logging) {
    currentLevel = conf.Level

    if len(conf.File) > 0 {
        file, err := os.OpenFile(conf.File, os.O_CREATE | os.O_APPEND | os.O_RDWR, 0666)
        if err != nil {
            Critical("Failed to open log file: %s", err)
        } else {
            defer file.Close()
            fileLogger = log.New(file, "", 0)
            fileLogger.SetOutput(&lumberjack.Logger{
                Filename: file.Name(),
                MaxSize: conf.MaxSize, // megabytes after which new file is created
                MaxBackups: conf.MaxBackups, // number of backups
                MaxAge: conf.MaxAge, // number of days
                Compress: conf.Compress,
            })
            logToFile = true
        }
    }
}
