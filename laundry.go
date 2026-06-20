package main

import (
	"fmt"
	"time"
)

func AddMachine(id, typeStr string, price int) error {
	if !ValidMachineType(typeStr) {
		return fmt.Errorf("无效的设备类型，只能是：滚筒洗衣机、波轮洗衣机、烘干机、洗烘一体")
	}
	if price <= 0 {
		return fmt.Errorf("价格必须是正整数（单位：分）")
	}

	machines, err := LoadMachines()
	if err != nil {
		return fmt.Errorf("加载设备数据失败：%w", err)
	}

	for _, m := range machines {
		if m.ID == id {
			return fmt.Errorf("设备ID %s 已存在", id)
		}
	}

	machine := Machine{
		ID:     id,
		Type:   MachineType(typeStr),
		Price:  price,
		Status: StatusIdle,
	}
	machines = append(machines, machine)

	if err := SaveMachines(machines); err != nil {
		return fmt.Errorf("保存设备数据失败：%w", err)
	}

	fmt.Printf("成功添加设备：%s (%s)，每次费用：%.2f 元\n", id, typeStr, float64(price)/100)
	return nil
}

func StartUsing(machineID, userName, phone string) error {
	machines, err := LoadMachines()
	if err != nil {
		return fmt.Errorf("加载设备数据失败：%w", err)
	}

	var machine *Machine
	for i := range machines {
		if machines[i].ID == machineID {
			machine = &machines[i]
			break
		}
	}

	if machine == nil {
		return fmt.Errorf("设备 %s 不存在", machineID)
	}

	if machine.Status != StatusIdle {
		return fmt.Errorf("设备 %s 当前状态为 %s，无法启动", machineID, machine.Status)
	}

	machine.Status = StatusInUse

	record := UsageRecord{
		ID:          fmt.Sprintf("%s-%d", machineID, time.Now().Unix()),
		MachineID:   machineID,
		UserName:    userName,
		Phone:       phone,
		StartTime:   time.Now(),
		Price:       machine.Price,
		IsCompleted: false,
	}

	records, err := LoadRecords()
	if err != nil {
		return fmt.Errorf("加载使用记录失败：%w", err)
	}
	records = append(records, record)

	if err := SaveMachines(machines); err != nil {
		return fmt.Errorf("保存设备状态失败：%w", err)
	}
	if err := SaveRecords(records); err != nil {
		return fmt.Errorf("保存使用记录失败：%w", err)
	}

	fmt.Printf("设备 %s 已启动\n", machineID)
	fmt.Printf("用户：%s\n", userName)
	fmt.Printf("电话：%s\n", phone)
	fmt.Printf("开始时间：%s\n", record.StartTime.Format("2006-01-02 15:04:05"))
	fmt.Printf("单价：%.2f 元\n", float64(machine.Price)/100)
	return nil
}

func FinishUsing(machineID string) error {
	machines, err := LoadMachines()
	if err != nil {
		return fmt.Errorf("加载设备数据失败：%w", err)
	}

	var machine *Machine
	for i := range machines {
		if machines[i].ID == machineID {
			machine = &machines[i]
			break
		}
	}

	if machine == nil {
		return fmt.Errorf("设备 %s 不存在", machineID)
	}

	if machine.Status != StatusInUse {
		return fmt.Errorf("设备 %s 当前状态为 %s，无法结束", machineID, machine.Status)
	}

	records, err := LoadRecords()
	if err != nil {
		return fmt.Errorf("加载使用记录失败：%w", err)
	}

	var record *UsageRecord
	for i := range records {
		if records[i].MachineID == machineID && !records[i].IsCompleted {
			record = &records[i]
			break
		}
	}

	if record == nil {
		return fmt.Errorf("未找到设备 %s 的进行中记录", machineID)
	}

	machine.Status = StatusIdle
	record.EndTime = time.Now()
	record.IsCompleted = true

	if err := SaveMachines(machines); err != nil {
		return fmt.Errorf("保存设备状态失败：%w", err)
	}
	if err := SaveRecords(records); err != nil {
		return fmt.Errorf("保存使用记录失败：%w", err)
	}

	fmt.Println("==================== 账单 ====================")
	fmt.Printf("设备编号：%s\n", machineID)
	fmt.Printf("设备类型：%s\n", machine.Type)
	fmt.Printf("用户：%s\n", record.UserName)
	fmt.Printf("电话：%s\n", record.Phone)
	fmt.Printf("开始时间：%s\n", record.StartTime.Format("2006-01-02 15:04:05"))
	fmt.Printf("结束时间：%s\n", record.EndTime.Format("2006-01-02 15:04:05"))
	fmt.Printf("使用时长：%d 分钟\n", int(record.EndTime.Sub(record.StartTime).Minutes()))
	fmt.Printf("本次费用：%.2f 元\n", float64(record.Price)/100)
	fmt.Println("========================================")
	return nil
}

func Report(dateStr string) error {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("日期格式错误，请使用 YYYY-MM-DD 格式")
	}

	records, err := LoadRecords()
	if err != nil {
		return fmt.Errorf("加载使用记录失败：%w", err)
	}

	reportMap := make(map[string]*ReportItem)
	for _, r := range records {
		if !r.IsCompleted {
			continue
		}
		startDate := r.StartTime.Format("2006-01-02")
		if startDate == dateStr {
			if _, ok := reportMap[r.MachineID]; !ok {
				reportMap[r.MachineID] = &ReportItem{MachineID: r.MachineID}
			}
			reportMap[r.MachineID].Count++
			reportMap[r.MachineID].Income += r.Price
		}
	}

	machines, err := LoadMachines()
	if err != nil {
		return fmt.Errorf("加载设备数据失败：%w", err)
	}

	fmt.Printf("============= %s 使用报表 =============\n", date.Format("2006-01-02"))
	fmt.Printf("%-12s %-16s %-8s %-10s\n", "设备编号", "设备类型", "使用次数", "收入")
	fmt.Println("----------------------------------------")

	totalCount := 0
	totalIncome := 0

	for _, m := range machines {
		item := reportMap[m.ID]
		count := 0
		income := 0
		if item != nil {
			count = item.Count
			income = item.Income
		}
		fmt.Printf("%-12s %-16s %-8d ¥%-9.2f\n", m.ID, m.Type, count, float64(income)/100)
		totalCount += count
		totalIncome += income
	}

	fmt.Println("----------------------------------------")
	fmt.Printf("%-28s %-8d ¥%-9.2f\n", "合计", totalCount, float64(totalIncome)/100)
	fmt.Println("========================================")
	return nil
}

func Status() error {
	machines, err := LoadMachines()
	if err != nil {
		return fmt.Errorf("加载设备数据失败：%w", err)
	}

	records, err := LoadRecords()
	if err != nil {
		return fmt.Errorf("加载使用记录失败：%w", err)
	}

	inProgressMap := make(map[string]*UsageRecord)
	for i := range records {
		if !records[i].IsCompleted {
			inProgressMap[records[i].MachineID] = &records[i]
		}
	}

	fmt.Println("============ 设备状态汇总 ============")
	fmt.Printf("%-12s %-16s %-10s %-16s %-16s\n", "设备编号", "设备类型", "状态", "当前用户", "已使用时间")
	fmt.Println("--------------------------------------------------------")

	for _, m := range machines {
		userName := "-"
		usageTime := "-"
		if m.Status == StatusInUse {
			if r, ok := inProgressMap[m.ID]; ok {
				userName = r.UserName
				minutes := int(time.Since(r.StartTime).Minutes())
				usageTime = fmt.Sprintf("%d 分钟", minutes)
			}
		}
		fmt.Printf("%-12s %-16s %-10s %-16s %-16s\n", m.ID, m.Type, m.Status, userName, usageTime)
	}

	if len(machines) == 0 {
		fmt.Println("暂无设备")
	}

	fmt.Println("========================================================")
	return nil
}
