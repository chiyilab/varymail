package pay

import "sync"

// Hub 订单支付结果的进程内订阅：WebSocket 按订单号订阅，
// 异步通知到账后向所有订阅者推送事件。
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan string]struct{} // orderNo -> subscribers
}

func NewHub() *Hub {
	return &Hub{subs: map[string]map[chan string]struct{}{}}
}

// Subscribe 订阅订单事件，返回接收通道；用完必须 Unsubscribe
func (h *Hub) Subscribe(orderNo string) chan string {
	ch := make(chan string, 4)
	h.mu.Lock()
	if h.subs[orderNo] == nil {
		h.subs[orderNo] = map[chan string]struct{}{}
	}
	h.subs[orderNo][ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(orderNo string, ch chan string) {
	h.mu.Lock()
	if m := h.subs[orderNo]; m != nil {
		delete(m, ch)
		if len(m) == 0 {
			delete(h.subs, orderNo)
		}
	}
	h.mu.Unlock()
}

// Publish 向订单的所有订阅者广播事件（paid / cancelled）
func (h *Hub) Publish(orderNo, event string) {
	h.mu.Lock()
	for ch := range h.subs[orderNo] {
		select {
		case ch <- event:
		default:
		}
	}
	h.mu.Unlock()
}
