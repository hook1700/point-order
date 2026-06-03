package order

import "fmt"

// Validate 校验创建订单请求
func (r *CreateReq) Validate() error {
	if len(r.Items) == 0 {
		return fmt.Errorf("订单商品不能为空")
	}
	if len(r.Items) > 50 {
		return fmt.Errorf("单笔订单商品数不能超过50")
	}

	// 检查是否有重复商品
	seen := make(map[int64]bool)
	for _, item := range r.Items {
		if item.ProductID <= 0 {
			return fmt.Errorf("商品ID无效")
		}
		if item.Quantity <= 0 || item.Quantity > 99 {
			return fmt.Errorf("商品数量必须在1-99之间")
		}
		if seen[item.ProductID] {
			return fmt.Errorf("商品 %d 重复", item.ProductID)
		}
		seen[item.ProductID] = true
	}
	return nil
}
