package types

import "github.com/domye/campus/internal/classroom/domain"

// ValidTimeSlots 合法的 timeSlot 取值
var ValidTimeSlots = domain.ValidTimeSlots

// CompoundTimeSlot 复合时间段映射：输入值 → 内部查询参数 + 附加检查节次
type CompoundTimeSlot = domain.CompoundTimeSlot

// CompoundTimeSlots 复合时间段映射表
var CompoundTimeSlots = domain.CompoundTimeSlots

// ClassroomFreeRequest 空教室查询请求
type ClassroomFreeRequest = domain.ClassroomFreeRequest

// ExternalClassroomResponse 外部 API 完整响应（client 层使用）
type ExternalClassroomResponse = domain.ExternalClassroomResponse

// ExternalClassroomRow 外部 API 教室行
type ExternalClassroomRow = domain.ExternalClassroomRow

// ClassroomRow 精简后的教室信息
type ClassroomRow = domain.ClassroomRow
