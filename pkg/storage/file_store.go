package storage

import (
	"encoding/json"
	"os"
	"finance-tracker/pkg/models"
)

// FileStore 负责交易数据的文件存储
type FileStore struct {
	FilePath string // 存储文件路径，如 "data/transactions.json"
}

// SaveTransactions 将交易列表保存到JSON文件
func (fs *FileStore) SaveTransactions(transactions []models.Transaction) error {
	// 1. 创建文件（如果存在则覆盖）
	file, err := os.Create(fs.FilePath)
	if err != nil {
		return err
	}
	defer file.Close() // 确保文件关闭

	// 2. 创建JSON编码器
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // 美化JSON格式
	
	// 3. 将交易数据编码为JSON并写入文件
	return encoder.Encode(transactions)
}

// LoadTransactions 从JSON文件加载交易列表
func (fs *FileStore) LoadTransactions() ([]models.Transaction, error) {
	// 1. 打开文件
	file, err := os.Open(fs.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，返回空切片（不是错误）
			return []models.Transaction{}, nil
		}
		return nil, err // 其他错误返回
	}
	defer file.Close()

	// 2. 创建JSON解码器
	var transactions []models.Transaction
	decoder := json.NewDecoder(file)
	
	// 3. 从JSON解码到交易切片
	err = decoder.Decode(&transactions)
	return transactions, err
}