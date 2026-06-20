package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

func printUsage() {
	fmt.Println("共享洗衣房设备管理工具")
	fmt.Println()
	fmt.Println("用法：")
	fmt.Println("  go run main.go <command> [arguments]")
	fmt.Println()
	fmt.Println("命令：")
	fmt.Println("  add-machine <ID> --type <类型> --price <价格>")
	fmt.Println("      添加设备，类型可选：滚筒洗衣机、波轮洗衣机、烘干机、洗烘一体")
	fmt.Println("      价格单位：分（整数）")
	fmt.Println()
	fmt.Println("  start <设备ID> --user <用户名> --phone <电话>")
	fmt.Println("      开始使用设备")
	fmt.Println()
	fmt.Println("  finish <设备ID>")
	fmt.Println("      结束使用设备，打印账单")
	fmt.Println()
	fmt.Println("  report --date <YYYY-MM-DD>")
	fmt.Println("      查看某天各设备的使用次数和收入")
	fmt.Println()
	fmt.Println("  status")
	fmt.Println("      查看所有设备当前状态汇总")
	fmt.Println()
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add-machine":
		handleAddMachine(os.Args[2:])
	case "start":
		handleStart(os.Args[2:])
	case "finish":
		handleFinish(os.Args[2:])
	case "report":
		handleReport(os.Args[2:])
	case "status":
		handleStatus(os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Printf("未知命令：%s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func handleAddMachine(args []string) {
	if len(args) < 1 {
		fmt.Println("错误：请指定设备ID")
		fmt.Println("用法：go run main.go add-machine <ID> --type <类型> --price <价格>")
		os.Exit(1)
	}

	machineID := args[0]
	fs := flag.NewFlagSet("add-machine", flag.ExitOnError)
	typeStr := fs.String("type", "", "设备类型：滚筒洗衣机、波轮洗衣机、烘干机、洗烘一体")
	priceStr := fs.String("price", "", "每次费用（单位：分，整数）")

	if err := fs.Parse(args[1:]); err != nil {
		os.Exit(1)
	}

	if *typeStr == "" {
		fmt.Println("错误：请使用 --type 指定设备类型")
		os.Exit(1)
	}

	if *priceStr == "" {
		fmt.Println("错误：请使用 --price 指定价格")
		os.Exit(1)
	}

	price, err := strconv.Atoi(*priceStr)
	if err != nil {
		fmt.Println("错误：价格必须是整数")
		os.Exit(1)
	}

	if err := AddMachine(machineID, *typeStr, price); err != nil {
		fmt.Printf("错误：%v\n", err)
		os.Exit(1)
	}
}

func handleStart(args []string) {
	if len(args) < 1 {
		fmt.Println("错误：请指定设备ID")
		fmt.Println("用法：go run main.go start <设备ID> --user <用户名> --phone <电话>")
		os.Exit(1)
	}

	machineID := args[0]
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	user := fs.String("user", "", "用户名")
	phone := fs.String("phone", "", "电话号码")

	if err := fs.Parse(args[1:]); err != nil {
		os.Exit(1)
	}

	if *user == "" {
		fmt.Println("错误：请使用 --user 指定用户名")
		os.Exit(1)
	}

	if *phone == "" {
		fmt.Println("错误：请使用 --phone 指定电话号码")
		os.Exit(1)
	}

	if err := StartUsing(machineID, *user, *phone); err != nil {
		fmt.Printf("错误：%v\n", err)
		os.Exit(1)
	}
}

func handleFinish(args []string) {
	if len(args) < 1 {
		fmt.Println("错误：请指定设备ID")
		fmt.Println("用法：go run main.go finish <设备ID>")
		os.Exit(1)
	}

	machineID := args[0]
	if err := FinishUsing(machineID); err != nil {
		fmt.Printf("错误：%v\n", err)
		os.Exit(1)
	}
}

func handleReport(args []string) {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	date := fs.String("date", "", "日期（YYYY-MM-DD）")

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	if *date == "" {
		fmt.Println("错误：请使用 --date 指定日期")
		fmt.Println("用法：go run main.go report --date <YYYY-MM-DD>")
		os.Exit(1)
	}

	if err := Report(*date); err != nil {
		fmt.Printf("错误：%v\n", err)
		os.Exit(1)
	}
}

func handleStatus(args []string) {
	if err := Status(); err != nil {
		fmt.Printf("错误：%v\n", err)
		os.Exit(1)
	}
}
