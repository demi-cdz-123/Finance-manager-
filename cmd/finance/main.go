package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"finance-tracker/pkg/models"
	"finance-tracker/pkg/services"
)

func main() {
	// 初始化记账系统
	tracker, err := services.NewFinanceTracker("data/transactions.json")
	if err != nil {
		fmt.Printf("初始化记账系统失败: %v\n", err)
		os.Exit(1)
		//立即终止程序
	}

	// 创建读取器
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("欢迎使用个人财务记账系统！")

	// 主循环，无限循环，直到遇到break和return语句
	for {
		showMenu()
		fmt.Print("请选择操作: ")
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			addTransaction(tracker, scanner)
		case "2":
			viewTransactions(tracker)
		case "3":
			viewTransactionByID(tracker, scanner)
		case "4":
			updateTransaction(tracker, scanner)
		case "5":
			deleteTransaction(tracker, scanner)
		case "6":
			viewStats(tracker)
		case "7":
			viewByCategory(tracker, scanner)
		case "8":
			exportToCSV(tracker, scanner)
		case "0":
			fmt.Println("感谢使用，再见！")
			//唯一退出循环的方式

			return
		default:
			fmt.Println("无效选择，请重新输入！")
		}
	}
}

func showMenu() {
	fmt.Println("\n========== 个人财务记账系统 ==========")
	fmt.Println("1. 添加交易记录")
	fmt.Println("2. 查看所有交易")
	fmt.Println("3. 查询交易详情")
	fmt.Println("4. 更新交易记录")
	fmt.Println("5. 删除交易记录")
	fmt.Println("6. 查看统计信息")
	fmt.Println("7. 按类别查看交易")
	fmt.Println("8. 导出为CSV文件")
	fmt.Println("0. 退出系统")
	fmt.Println("=====================================")
}

func addTransaction(tracker *services.FinanceTracker, scanner *bufio.Scanner) {
	fmt.Println("\n--- 添加交易记录 ---")

	// 获取交易类型
	var ttype models.TransactionType
	for {
		fmt.Print("交易类型 (1-收入, 2-支出): ")
		scanner.Scan()
		typeChoice := strings.TrimSpace(scanner.Text())
		if typeChoice == "1" {
			ttype = models.Income
			break
		} else if typeChoice == "2" {
			ttype = models.Expense
			break
		} else {
			fmt.Println("请输入有效选项 (1 或 2)")
		}
	}

	// 获取金额
	var amount float64
	for {
		fmt.Print("金额: ")
		scanner.Scan()
		amountStr := strings.TrimSpace(scanner.Text())
		var err error
		amount, err = strconv.ParseFloat(amountStr, 64)
		if err != nil || amount <= 0 {
			fmt.Println("请输入有效的金额（大于0）")
			continue
		}
		break
	}

	// 获取类别
	fmt.Print("类别 (如: 餐饮, 交通, 工资等): ")
	scanner.Scan()
	category := strings.TrimSpace(scanner.Text())

	// 获取描述
	fmt.Print("描述: ")
	scanner.Scan()
	description := strings.TrimSpace(scanner.Text())

	// 添加交易
	err := tracker.AddTransaction(ttype, amount, category, description, TransactionDate)
	if err != nil {
		fmt.Printf("添加交易失败: %v\n", err)
	} else {
		fmt.Println("交易记录添加成功！")
	}
}

func viewTransactions(tracker *services.FinanceTracker) {
	fmt.Println("\n--- 所有交易记录 ---")
	transactions := tracker.GetTransactions()

	if len(transactions) == 0 {
		fmt.Println("暂无交易记录")
		return
	}

	fmt.Printf("%-5s %-8s %-10s %-10s %-20s %-20s\n",
		"ID", "类型", "金额", "类别", "描述", "日期")
	fmt.Println(strings.Repeat("-", 80))

	for _, transaction := range transactions {
		fmt.Printf("%-5d %-8s %-10.2f %-10s %-20s %-20s\n",
			transaction.ID,
			transaction.Type,
			transaction.Amount,
			transaction.Category,
			transaction.Description,
			transaction.Date.Format("2006-01-02 15:04"))
	}
}

func viewTransactionByID(tracker *services.FinanceTracker, scanner *bufio.Scanner) {
	fmt.Println("\n--- 查询交易详情 ---")
	fmt.Print("请输入交易ID: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("无效的ID格式")
		return
	}

	transaction, err := tracker.GetTransactionByID(id)
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Println("\n--- 交易详情 ---")
	fmt.Printf("ID: %d\n", transaction.ID)
	fmt.Printf("类型: %s\n", transaction.Type)
	fmt.Printf("金额: %.2f\n", transaction.Amount)
	fmt.Printf("类别: %s\n", transaction.Category)
	fmt.Printf("描述: %s\n", transaction.Description)
	fmt.Printf("日期: %s\n", transaction.Date.Format("2006-01-02 15:04:05"))
}

func updateTransaction(tracker *services.FinanceTracker, scanner *bufio.Scanner) {
	fmt.Println("\n--- 更新交易记录 ---")
	fmt.Print("请输入要更新的交易ID: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("无效的ID格式")
		return
	}

	// 检查交易是否存在
	_, err = tracker.GetTransactionByID(id)
	if err != nil {
		fmt.Printf("交易不存在: %v\n", err)
		return
	}

	// 获取新信息
	var ttype models.TransactionType
	for {
		fmt.Print("新的交易类型 (1-收入, 2-支出): ")
		scanner.Scan()
		typeChoice := strings.TrimSpace(scanner.Text())
		if typeChoice == "1" {
			ttype = models.Income
			break
		} else if typeChoice == "2" {
			ttype = models.Expense
			break
		} else {
			fmt.Println("请输入有效选项 (1 或 2)")
		}
	}

	var amount float64
	for {
		fmt.Print("新的金额: ")
		scanner.Scan()
		amountStr := strings.TrimSpace(scanner.Text())
		var err error
		amount, err = strconv.ParseFloat(amountStr, 64)
		if err != nil || amount <= 0 {
			fmt.Println("请输入有效的金额（大于0）")
			continue
		}
		break
	}

	fmt.Print("新的类别: ")
	scanner.Scan()
	category := strings.TrimSpace(scanner.Text())

	fmt.Print("新的描述: ")
	scanner.Scan()
	description := strings.TrimSpace(scanner.Text())

	// 更新交易
	err = tracker.UpdateTransaction(id, ttype, amount, category, description)
	if err != nil {
		fmt.Printf("更新交易失败: %v\n", err)
	} else {
		fmt.Println("交易记录更新成功！")
	}
}

func deleteTransaction(tracker *services.FinanceTracker, scanner *bufio.Scanner) {
	fmt.Println("\n--- 删除交易记录 ---")
	fmt.Print("请输入要删除的交易ID: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("无效的ID格式")
		return
	}

	// 确认删除
	fmt.Printf("确定要删除ID为 %d 的交易记录吗？(y/N): ", id)
	scanner.Scan()
	confirm := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if confirm != "y" && confirm != "yes" {
		fmt.Println("取消删除操作")
		return
	}

	err = tracker.DeleteTransaction(id)
	if err != nil {
		fmt.Printf("删除交易失败: %v\n", err)
	} else {
		fmt.Println("交易记录删除成功！")
	}
}

func viewStats(tracker *services.FinanceTracker) {
	fmt.Println("\n--- 财务统计信息 ---")
	tracker.PrintStats()
}

func viewByCategory(tracker *services.FinanceTracker, scanner *bufio.Scanner) {
	fmt.Println("\n--- 按类别查看交易 ---")
	fmt.Print("请输入类别名称: ")
	scanner.Scan()
	category := strings.TrimSpace(scanner.Text())

	transactions := tracker.GetTransactionByCategory(category)

	if len(transactions) == 0 {
		fmt.Printf("未找到类别为 '%s' 的交易记录\n", category)
		return
	}

	fmt.Printf("\n类别 '%s' 的交易记录:\n", category)
	fmt.Printf("%-5s %-8s %-10s %-20s %-20s\n",
		"ID", "类型", "金额", "描述", "日期")
	fmt.Println(strings.Repeat("-", 70))

	var total float64
	for _, transaction := range transactions {
		fmt.Printf("%-5d %-8s %-10.2f %-20s %-20s\n",
			transaction.ID,
			transaction.Type,
			transaction.Amount,
			transaction.Description,
			transaction.Date.Format("2006-01-02 15:04"))
		total += transaction.Amount
	}

	fmt.Printf("\n该类别总金额: %.2f\n", total)
}

func exportToCSV(tracker *services.FinanceTracker, scanner *bufio.Scanner) {
	fmt.Println("\n--- 导出为CSV文件 ---")
	fmt.Print("请输入文件名 (默认: transactions.csv): ")
	scanner.Scan()
	filename := strings.TrimSpace(scanner.Text())

	if filename == "" {
		filename = "transactions.csv"
	}

	// 确保文件名以 .csv 结尾
	if !strings.HasSuffix(strings.ToLower(filename), ".csv") {
		filename += ".csv"
	}

	err := tracker.ExportToCSV(filename)
	if err != nil {
		fmt.Printf("导出失败: %v\n", err)
	} else {
		fmt.Printf("成功导出到文件: %s\n", filename)
	}
}
