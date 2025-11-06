package main

import (
	"finance-tracker/internal/config"
	"finance-tracker/pkg/models"
	"finance-tracker/pkg/services"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 先声明一个全局变量，类型为nil
var tracker *services.FinanceTracker

func main() {
	cfg, err := config.Load()
	if err != nil {
		fyne.LogError("Failed to load config:", err)
	}
	// 创建实例，把结构体的指针赋值给全局变量
	tracker, err = services.NewFinanceTracker(cfg.Storage.FilePath)
	if err != nil {
		fyne.LogError("初始化失败", err)
	}

	myApp := app.NewWithID("com.finance-tracker.gui")
	myWindow := myApp.NewWindow("个人财务记账系统")
	myWindow.Resize(fyne.NewSize(1000, 700))

	// 创建主界面
	mainContent := createMainUI(myWindow)
	myWindow.SetContent(mainContent)
	myWindow.ShowAndRun()
}

// 创建主界面，包含导航菜单
func createMainUI(window fyne.Window) fyne.CanvasObject {
	// 创建导航菜单
	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("添加交易", theme.ContentAddIcon(), createAddTransactionUI()),
		container.NewTabItemWithIcon("交易列表", theme.ListIcon(), createTransactionListUI()),
		container.NewTabItemWithIcon("统计信息", theme.GridIcon(), createStatsUI()),
	)

	tabs.SetTabLocation(container.TabLocationTop)
	return tabs
}

// 创建添加交易界面
func createAddTransactionUI() fyne.CanvasObject {
	// 交易类型选择，创建单选
	typeRadio := widget.NewRadioGroup([]string{"收入", "支出"}, nil)
	typeRadio.Horizontal = true
	typeRadio.SetSelected("收入")

	// 金额输入
	amountEntry := widget.NewEntry()
	amountEntry.SetPlaceHolder("请输入金额")

	// 类别输入
	categoryEntry := widget.NewEntry()
	categoryEntry.SetPlaceHolder("例如：餐饮、交通、工资")
	//交易时间选择
	currentYear := time.Now().Year()
	var years []string
	for i := currentYear; i <= currentYear+100; i++ {
		years = append(years, strconv.Itoa(i))
	}
	yearSelect := widget.NewSelect(years, nil)
	yearSelect.SetSelected(strconv.Itoa(currentYear))
	var months []string
	//月份下拉框
	for i := 1; i <= 12; i++ {
		months = append(months, fmt.Sprintf("%02d", i))
	}
	monthSelect := widget.NewSelect(months, nil)
	monthSelect.SetSelected(fmt.Sprintf("%02d", int(time.Now().Month())))
	var days []string
	for i := 1; i <= 31; i++ {
		days = append(days, fmt.Sprintf("%02d", i))
	}
	daySelect := widget.NewSelect(days, nil)
	daySelect.SetSelected(fmt.Sprintf("%02d", time.Now().Day()))
	// 描述输入
	descriptionEntry := widget.NewEntry()
	descriptionEntry.SetPlaceHolder("交易描述")

	// 状态标签
	statusLabel := widget.NewLabel("")

	// 添加按钮
	addButton := widget.NewButtonWithIcon("添加交易", theme.ContentAddIcon(), func() {
		// 获取交易类型
		var ttype models.TransactionType
		if typeRadio.Selected == "收入" {
			ttype = models.Income
		} else {
			ttype = models.Expense
		}

		// 获取金额
		amount, err := strconv.ParseFloat(amountEntry.Text, 64)
		if err != nil || amount <= 0 {
			statusLabel.SetText("错误请输入有效的金额大于0")
			return
		}
		//解析交易时间
		year, err := strconv.Atoi(yearSelect.Selected)
		month, err := strconv.Atoi(monthSelect.Selected)
		day, err := strconv.Atoi(daySelect.Selected)
		transactionDate := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
		// 添加交易
		err = tracker.AddTransaction(
			ttype,
			amount,
			categoryEntry.Text,
			descriptionEntry.Text,
			transactionDate,
		)

		if err != nil {
			statusLabel.SetText("添加失败: " + err.Error())
		} else {
			statusLabel.SetText("交易记录添加成功！")
			// 清空表单
			amountEntry.SetText("")
			categoryEntry.SetText("")
			descriptionEntry.SetText("")
			yearSelect.SetSelected(strconv.Itoa(currentYear))
			monthSelect.SetSelected(fmt.Sprintf("%02d", int(time.Now().Month())))
			daySelect.SetSelected(fmt.Sprintf("%02d", time.Now().Day()))
		}
	})

	// 创建表单
	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "交易类型:", Widget: typeRadio},
			{Text: "金额:", Widget: amountEntry},
			{Text: "类别:", Widget: categoryEntry},
			{Text: "描述:", Widget: descriptionEntry},
			{Text: "交易时间", Widget: container.NewHBox(
				widget.NewLabel("年:"), yearSelect,
				widget.NewLabel("月:"), monthSelect,
				widget.NewLabel("日:"), daySelect,
			)},
		},
		SubmitText: "添加交易",
		OnSubmit: func() {
			addButton.OnTapped()
		},
	}

	return container.NewVBox(
		widget.NewLabelWithStyle("添加新交易", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		layout.NewSpacer(),
		container.NewPadded(form),
		layout.NewSpacer(),
		addButton,
		widget.NewSeparator(),
		statusLabel,
	)
}

// 创建交易列表界面
func createTransactionListUI() fyne.CanvasObject {
	// 创建表格（修复操作列按钮显示）
	table := widget.NewTable(
		// 函数1：返回表格行数和列数（7列：6个数据列+1个操作列）
		func() (int, int) {
			transactions := tracker.GetTransactions()
			return len(transactions) + 1, 7 // +1 for header row, +1 for action column
		},
		// 函数2：创建单元格（用Container包裹，支持显示按钮）
		func() fyne.CanvasObject {
			// 单元格容器：居中对齐，默认放占位符Label
			return container.NewCenter(widget.NewLabel("占位符"))
		},
		// 函数3：给每个单元格赋值（核心修复操作列）
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			transactions := tracker.GetTransactions()

			// 表头处理
			if id.Row == 0 {
				headers := []string{"ID", "类型", "金额", "类别", "描述", "日期", "操作"}
				if id.Col < len(headers) {
					// 从容器中取出Label，设置表头文字并加粗
					label := obj.(*fyne.Container).Objects[0].(*widget.Label)
					label.SetText(headers[id.Col])
					label.TextStyle = fyne.TextStyle{Bold: true}
				}
				return
			}

			// 数据行处理（排除表头行）
			if id.Row-1 < len(transactions) {
				transaction := transactions[id.Row-1]
				switch id.Col {
				case 0: // ID列
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText(fmt.Sprintf("%d", transaction.ID))
				case 1: // 类型列
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText(string(transaction.Type))
				case 2: // 金额列（保留2位小数）
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText(fmt.Sprintf("%.2f", transaction.Amount))
				case 3: // 类别列
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText(transaction.Category)
				case 4: // 描述列
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText(transaction.Description)

				case 5: // 日期列（格式化显示交易日期）
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText(transaction.TransactionDate.Format("2006-01-02"))
				case 6: // 操作列（显示编辑/删除按钮）
					// 编辑按钮：点击触发编辑对话框
					editButton := widget.NewButton("编辑", func() {
						showEditTransactionDialog(transaction)
					})
					editButton.Resize(fyne.NewSize(60, 25)) // 缩小按钮尺寸，适配表格

					// 删除按钮：点击触发删除确认对话框
					deleteButton := widget.NewButton("删除", func() {
						showDeleteConfirmation(transaction.ID)
					})
					deleteButton.Resize(fyne.NewSize(60, 25)) // 缩小按钮尺寸

					// 按钮容器：水平排列两个按钮，居中显示
					buttons := container.NewHBox(
						layout.NewSpacer(), // 左侧留白，让按钮居中
						editButton,
						widget.NewSeparator(), // 按钮之间加分隔线
						deleteButton,
						layout.NewSpacer(), // 右侧留白，让按钮居中
					)

					// 替换单元格内容为按钮容器（解决"变量未使用"错误）
					obj.(*fyne.Container).Objects = []fyne.CanvasObject{buttons}
				default: // 其他列显示空文本
					obj.(*fyne.Container).Objects[0].(*widget.Label).SetText("")
				}
			}
		},
	)
	table.SetColumnWidth(0, 60)  // ID列
	table.SetColumnWidth(1, 80)  // 类型列
	table.SetColumnWidth(2, 100) // 金额列
	table.SetColumnWidth(3, 120) // 类别列
	table.SetColumnWidth(4, 150) // 描述列
	table.SetColumnWidth(5, 120) // 日期列（增加宽度以适应日期格式）
	table.SetColumnWidth(6, 180) // 操作列

	// 刷新按钮：点击更新表格数据
	refreshButton := widget.NewButtonWithIcon("刷新", theme.ViewRefreshIcon(), func() {
		table.Refresh()
	})

	// 布局：刷新按钮在顶部，表格占满下方
	return container.NewBorder(
		container.NewHBox(refreshButton),
		nil, nil, nil,
		table,
	)
}

// 显示编辑交易对话框
func showEditTransactionDialog(transaction models.Transaction) {
	// 创建编辑窗口
	editWindow := fyne.CurrentApp().NewWindow("编辑交易")
	editWindow.Resize(fyne.NewSize(400, 300))

	// 交易类型选择
	typeRadio := widget.NewRadioGroup([]string{"收入", "支出"}, nil)
	typeRadio.Horizontal = true
	if transaction.Type == models.Income {
		typeRadio.SetSelected("收入")
	} else {
		typeRadio.SetSelected("支出")
	}

	// 金额输入
	amountEntry := widget.NewEntry()
	amountEntry.SetText(fmt.Sprintf("%.2f", transaction.Amount))

	// 类别输入
	categoryEntry := widget.NewEntry()
	categoryEntry.SetText(transaction.Category)

	// 描述输入
	descriptionEntry := widget.NewEntry()
	descriptionEntry.SetText(transaction.Description)

	// 状态标签
	statusLabel := widget.NewLabel("")

	// 更新按钮
	updateButton := widget.NewButton("更新交易", func() {
		// 获取交易类型
		var ttype models.TransactionType
		if typeRadio.Selected == "收入" {
			ttype = models.Income
		} else {
			ttype = models.Expense
		}

		// 获取金额
		amount, err := strconv.ParseFloat(amountEntry.Text, 64)
		if err != nil || amount <= 0 {
			statusLabel.SetText("错误：请输入有效的金额（大于0）")
			return
		}

		// 更新交易
		err = tracker.UpdateTransaction(
			transaction.ID,
			ttype,
			amount,
			categoryEntry.Text,
			descriptionEntry.Text,
		)

		if err != nil {
			statusLabel.SetText("更新失败: " + err.Error())
		} else {
			statusLabel.SetText("交易记录更新成功！")
			// 关闭窗口
			editWindow.Close()
		}
	})

	// 创建表单
	form := container.NewVBox(
		widget.NewLabel("交易类型:"),
		typeRadio,
		widget.NewLabel("金额:"),
		amountEntry,
		widget.NewLabel("类别:"),
		categoryEntry,
		widget.NewLabel("描述:"),
		descriptionEntry,
	)

	content := container.NewVBox(
		widget.NewLabelWithStyle("编辑交易", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		form,
		updateButton,
		statusLabel,
	)

	editWindow.SetContent(content)
	editWindow.Show()
}

// 显示删除确认对话框
func showDeleteConfirmation(id int) {
	confirmDialog := fyne.CurrentApp().NewWindow("确认删除")
	confirmDialog.Resize(fyne.NewSize(300, 150))

	message := widget.NewLabel(fmt.Sprintf("确定要删除ID为 %d 的交易记录吗？", id))
	message.Wrapping = fyne.TextWrapBreak

	yesButton := widget.NewButton("确定", func() {
		err := tracker.DeleteTransaction(id)
		if err != nil {
			// 显示错误信息
			errorDialog := fyne.CurrentApp().NewWindow("删除失败")
			errorLabel := widget.NewLabel("删除失败: " + err.Error())
			okButton := widget.NewButton("确定", func() {
				errorDialog.Close()
			})
			errorDialog.SetContent(container.NewVBox(errorLabel, okButton))
			errorDialog.Show()
		}
		confirmDialog.Close()
	})

	noButton := widget.NewButton("取消", func() {
		confirmDialog.Close()
	})

	buttons := container.NewHBox(yesButton, noButton)
	content := container.NewVBox(message, layout.NewSpacer(), buttons)

	confirmDialog.SetContent(content)
	confirmDialog.Show()
}

// 创建统计信息界面
func createStatsUI() fyne.CanvasObject {
	// 统计信息标签
	incomeLabel := widget.NewLabel("总收入: 0.00")
	expenseLabel := widget.NewLabel("总支出: 0.00")
	balanceLabel := widget.NewLabel("余额: 0.00")

	// 刷新统计信息
	refreshStats := func() {
		incomeLabel.SetText(fmt.Sprintf("总收入: %.2f", tracker.GetTotalIncome()))
		expenseLabel.SetText(fmt.Sprintf("总支出: %.2f", tracker.GetTotalExpense()))
		balanceLabel.SetText(fmt.Sprintf("余额: %.2f", tracker.GetBalance()))
	}

	// 初始化统计信息
	refreshStats()

	// 刷新按钮
	refreshButton := widget.NewButtonWithIcon("刷新", theme.ViewRefreshIcon(), refreshStats)

	// 导出报表按钮
	exportButton := widget.NewButtonWithIcon("导出报表", theme.DocumentSaveIcon(), func() {
		// 创建保存文件对话框
		fileDialog := dialog.NewFileSave(
			func(writer fyne.URIWriteCloser, err error) {
				if err != nil {
					showErrorDialog("导出失败", fmt.Sprintf("打开文件失败: %v", err))
					return
				}
				if writer == nil {
					return // 用户取消了操作
				}
				defer writer.Close()

				// 获取文件名
				filename := writer.URI().Path()

				// 确保文件名以 .csv 结尾
				if !strings.HasSuffix(strings.ToLower(filename), ".csv") {
					filename += ".csv"
				}

				// 导出到CSV
				err = tracker.ExportToCSV(filename)
				if err != nil {
					showErrorDialog("导出失败", fmt.Sprintf("导出失败: %v", err))
				} else {
					showSuccessDialog("导出成功", fmt.Sprintf("成功导出到文件: %s", filename))
				}
			},
			fyne.CurrentApp().Driver().AllWindows()[0],
		)
		fileDialog.SetFileName("transactions.csv")
		fileDialog.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
		fileDialog.Show()
	})

	// 类别统计表格
	categoryTable := widget.NewTable(
		func() (int, int) {
			categorySummary := tracker.GetCategorySummary()
			return len(categorySummary) + 1, 3 // +1 for header row, +1 for percentage column
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("占位符")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			categorySummary := tracker.GetCategorySummary()
			total := tracker.GetBalance()
			if total <= 0 {
				total = 1 // 避免除零错误
			}

			// 表头
			if id.Row == 0 {
				headers := []string{"类别", "金额", "占比"}
				if id.Col < len(headers) {
					obj.(*widget.Label).SetText(headers[id.Col])
					obj.(*widget.Label).TextStyle = fyne.TextStyle{Bold: true}
				}
				return
			}

			// 数据行
			if id.Row-1 < len(categorySummary) {
				i := 0
				for category, amount := range categorySummary {
					if i == id.Row-1 {
						switch id.Col {
						case 0:
							obj.(*widget.Label).SetText(category)
						case 1:
							obj.(*widget.Label).SetText(fmt.Sprintf("%.2f", amount))
						case 2:
							percentage := (amount / total) * 100
							obj.(*widget.Label).SetText(fmt.Sprintf("%.1f%%", percentage))
						}
						break
					}
					i++
				}
			}
		},
	)

	// 按类别查看
	categoryEntry := widget.NewEntry()
	categoryEntry.SetPlaceHolder("输入类别名称")

	viewByCategoryButton := widget.NewButton("按类别查看", func() {
		category := categoryEntry.Text
		if category == "" {
			return
		}

		transactions := tracker.GetTransactionByCategory(category)
		if len(transactions) == 0 {
			// 显示无记录信息
			infoDialog := fyne.CurrentApp().NewWindow("查询结果")
			infoLabel := widget.NewLabel(fmt.Sprintf("未找到类别为 '%s' 的交易记录", category))
			okButton := widget.NewButton("确定", func() {
				infoDialog.Close()
			})
			infoDialog.SetContent(container.NewVBox(infoLabel, okButton))
			infoDialog.Show()
			return
		}

		// 显示类别交易列表
		showCategoryTransactions(category, transactions)
	})

	categorySearch := container.NewHBox(
		widget.NewLabel("类别:"),
		categoryEntry,
		viewByCategoryButton,
	)

	return container.NewVBox(
		widget.NewLabelWithStyle("财务统计", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		incomeLabel,
		expenseLabel,
		balanceLabel,
		widget.NewSeparator(),
		container.NewHBox(refreshButton, exportButton), // 添加导出按钮
		widget.NewSeparator(),
		widget.NewLabel("类别统计:"),
		categoryTable,
		widget.NewSeparator(),
		categorySearch,
	)
}

// 显示错误对话框
func showErrorDialog(title, message string) {
	dialog := fyne.CurrentApp().NewWindow(title)
	dialog.Resize(fyne.NewSize(300, 150))

	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord
	okButton := widget.NewButton("确定", func() {
		dialog.Close()
	})

	content := container.NewVBox(label, layout.NewSpacer(), okButton)
	dialog.SetContent(content)
	dialog.Show()
}

// 显示成功对话框
func showSuccessDialog(title, message string) {
	dialog := fyne.CurrentApp().NewWindow(title)
	dialog.Resize(fyne.NewSize(300, 150))

	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord
	okButton := widget.NewButton("确定", func() {
		dialog.Close()
	})

	content := container.NewVBox(label, layout.NewSpacer(), okButton)
	dialog.SetContent(content)
	dialog.Show()
}

// 显示特定类别的交易列表
func showCategoryTransactions(category string, transactions []models.Transaction) {
	dialog := fyne.CurrentApp().NewWindow(fmt.Sprintf("类别 '%s' 的交易记录", category))
	dialog.Resize(fyne.NewSize(800, 400))

	table := widget.NewTable(
		func() (int, int) {
			return len(transactions) + 1, 5 // +1 for header
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("占位符")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			// 表头
			if id.Row == 0 {
				headers := []string{"ID", "类型", "金额", "描述", "日期"}
				if id.Col < len(headers) {
					obj.(*widget.Label).SetText(headers[id.Col])
					obj.(*widget.Label).TextStyle = fyne.TextStyle{Bold: true}
				}
				return
			}

			// 数据行
			if id.Row-1 < len(transactions) {
				transaction := transactions[id.Row-1]
				switch id.Col {
				case 0:
					obj.(*widget.Label).SetText(fmt.Sprintf("%d", transaction.ID))
				case 1:
					obj.(*widget.Label).SetText(string(transaction.Type))
				case 2:
					obj.(*widget.Label).SetText(fmt.Sprintf("%.2f", transaction.Amount))
				case 3:
					obj.(*widget.Label).SetText(transaction.Description)
				case 4:
					obj.(*widget.Label).SetText(transaction.Date.Format("2006-01-02 15:04"))
				}
			}
		},
	)

	dialog.SetContent(table)
	dialog.Show()
}
