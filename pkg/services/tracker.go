package services

import (
	"encoding/csv"
	"errors"
	"finance-tracker/pkg/models"
	"finance-tracker/pkg/storage"
	"fmt"
	"os"
	"time"
)

// 记账系统
type FinanceTracker struct {
	transactions []models.Transaction
	store        *storage.FileStore
	nextID       int
}

func NewFinanceTracker(filepath string) (*FinanceTracker, error) {
	store := &storage.FileStore{FilePath: filepath}
	transactions, err := store.LoadTransactions()
	if err != nil {
		return nil, fmt.Errorf("加载数据失败： %v", err)
	}
	nextID := 1
	if len(transactions) > 0 {
		nextID = transactions[len(transactions)-1].ID + 1
	}
	return &FinanceTracker{
		transactions: transactions,
		store:        store,
		nextID:       nextID,
	}, nil
}

// 这个函数的作用是：创建一条新的交易记录，把它加到账本里，然后立刻保存到文件中
// （fc *FinanceTracker)表示这是一个接收者(receiver)，意味着这个函数是属于 FinanceTracker 类型的方法
// 可以在函数内部访问 FinanceTracker 结体的字段，比如 fc.transactions
func (fc *FinanceTracker) AddTransaction(
	ttype models.TransactionType, //交易类型  收入还是支出
	amount float64,
	category string, //餐饮，交通
	description string, //午餐，
	transactionDate time.Time,
) error {
	if amount <= 0 {
		return errors.New("金额大于零")
	}
	newTx := models.Transaction{
		ID:              fc.nextID, // 把 fc.nextID 的值赋给 ID 字段，：左边是字面量，右边是变量
		Type:            ttype,
		Amount:          amount,
		Category:        category,
		Description:     description,
		Date:            time.Now(),
		TransactionDate: transactionDate,
	}
	fc.transactions = append(fc.transactions, newTx)
	fc.nextID++
	return fc.store.SaveTransactions(fc.transactions)
}

// 在Go中，切片是引用类型，返回切片并不会复制所有数据，而是返回指向同一数据的引用
func (fc *FinanceTracker) GetTransactions() []models.Transaction {
	return fc.transactions
}

// 遍历所有交易记录如果找到ID匹配的交易，返回该交易的指针，如果遍历完都没找到，返回nil和错误信息
func (fc *FinanceTracker) GetTransactionByID(id int) (*models.Transaction, error) {
	//第一个变量 i：表示当前元素的索引（index）第二个变量 transaction：表示当前元素的值（value）
	for i, transaction := range fc.transactions {
		if transaction.ID == id {
			return &fc.transactions[i], nil
		}
	}
	return nil, fmt.Errorf("未找到ID为 %d 的交易记录", id)
}

func (fc *FinanceTracker) DeleteTransaction(id int) error {
	for i, transaction := range fc.transactions {
		if transaction.ID == id {
			//fc.transactions[:i] - 获取索引i之前的所有元素,fc.transactions[i+1:] - 获取索引i之后的所有元素
			//append(slice1, slice2...) - 将两个切片连接起来，
			fc.transactions = append(fc.transactions[:i], fc.transactions[i+1:]...)
			return fc.store.SaveTransactions(fc.transactions)
		}
	}
	return nil
}

func (fc *FinanceTracker) UpdateTransaction(id int, ttype models.TransactionType, amount float64,
	category string, description string) error {
	if amount <= 0 {
		return errors.New("金额大于零")
	}
	for i, transaction := range fc.transactions {
		if transaction.ID == id {
			fc.transactions[i].Type = ttype
			fc.transactions[i].Amount = amount
			fc.transactions[i].Category = category
			fc.transactions[i].Description = description

			return fc.store.SaveTransactions(fc.transactions)
		}
	}
	return fmt.Errorf("未找到ID为%d的交易", id)
}

// 计算收入
func (fc *FinanceTracker) GetTotalIncome() float64 {
	var total float64
	for _, transaction := range fc.transactions {
		if transaction.Type == models.Income {
			total += transaction.Amount
		}
	}
	return total
}

// 计算支出
func (fc *FinanceTracker) GetTotalExpense() float64 {
	var total float64
	for _, transaction := range fc.transactions {
		if transaction.Type == models.Expense {
			total += transaction.Amount
		}
	}
	return total
}

// 计算余额
func (fc *FinanceTracker) GetBalance() float64 {
	return fc.GetTotalIncome() - fc.GetTotalExpense()
}

// 按类别获取交易记录
func (fc *FinanceTracker) GetTransactionByCategory(category string) []models.Transaction {
	var result []models.Transaction
	for _, transaction := range fc.transactions {
		if transaction.Category == category {
			result = append(result, transaction)
		}
	}
	return result
}

// 按类别汇总，map[string]float64 类型，即字符串到浮点数的映射
func (fc *FinanceTracker) GetCategorySummary() map[string]float64 {
	summary := make(map[string]float64)
	for _, transaction := range fc.transactions {
		summary[transaction.Category] += transaction.Amount
	}
	return summary
}

// 按时间范围查询
func (fc *FinanceTracker) GetTransactionsByDateRange(start, end time.Time) []models.Transaction {
	var result []models.Transaction
	for _, transaction := range fc.transactions {
		if !transaction.Date.Before(start) && !transaction.Date.After(end) {
			result = append(result, transaction)
		}
	}
	return result
}

// 导出交易记录为CSV文件
func (fc *FinanceTracker) ExportToCSV(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	header := []string{"ID", "类型", "金额", "类别", "描述", "日期"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入表头失败: %v", err)
	}

	// 写入交易记录
	for _, transaction := range fc.transactions {
		record := []string{
			fmt.Sprintf("%d", transaction.ID),
			string(transaction.Type),
			fmt.Sprintf("%.2f", transaction.Amount),
			transaction.Category,
			transaction.Description,
			transaction.Date.Format("2006-01-02 15:04:05"),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入记录失败: %v", err)
		}
	}

	return nil
}

// 交易统计信息
type TransactionStats struct {
	TotalTransactions int
	TotalIncome       float64
	TotalExpense      float64
	Balance           float64
	Categories        int
}

// 获取交易统计信息
func (fc *FinanceTracker) GetStats() TransactionStats {
	stats := TransactionStats{
		TotalTransactions: len(fc.transactions),
		TotalIncome:       fc.GetTotalIncome(),
		TotalExpense:      fc.GetTotalExpense(),
		Balance:           fc.GetBalance(),
		Categories:        len(fc.GetCategorySummary()),
	}

	return stats
}

// 打印统计信息
func (fc *FinanceTracker) PrintStats() {
	stats := fc.GetStats()

	fmt.Println("=== 财务统计 ===")
	fmt.Printf("总交易数: %d\n", stats.TotalTransactions)
	fmt.Printf("总收入: %.2f\n", stats.TotalIncome)
	fmt.Printf("总支出: %.2f\n", stats.TotalExpense)
	fmt.Printf("余额: %.2f\n", stats.Balance)
	fmt.Printf("交易类别数: %d\n", stats.Categories)

	// 打印类别汇总
	fmt.Println("\n=== 类别汇总 ===")
	summary := fc.GetCategorySummary()
	for category, amount := range summary {
		fmt.Printf("%s: %.2f\n", category, amount)
	}
}
