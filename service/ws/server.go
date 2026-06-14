package ws

import (
	"fmt"
	"sync"
)

var (
	ConnManager *Server
	once        sync.Once
)

type Server struct {
	connMap   sync.Map    // 登录的用户连接 k-用户userid v-连接
	taskQueue []chan *Req // 工作池
}

func GetServer() *Server {
	once.Do(func() {
		ConnManager = &Server{
			taskQueue: make([]chan *Req, 10), // 初始worker队列中，worker个数
		}
	})
	return ConnManager
}

// StartOneWorker 启动 worker 的工作流程
func (cm *Server) StartOneWorker(workerID int, taskQueue chan *Req) {
	fmt.Println("Worker ID = ", workerID, " is started.")
	for {
		select {
		case req := <-taskQueue:
			req.f()
		}
	}
}

// StartWorkerPool 启动 worker 工作池
func (cm *Server) StartWorkerPool() {
	// 初始化并启动 worker 工作池
	for i := 0; i < len(cm.taskQueue); i++ {
		// 初始化
		cm.taskQueue[i] = make(chan *Req, 1024) // 初始化worker队列中，每个worker的队列长度
		// 启动worker
		go cm.StartOneWorker(i, cm.taskQueue[i])
	}
}

// GetConnAll 获取全部连接
func (cm *Server) GetConnAll() []*Conn {
	conns := make([]*Conn, 0)
	cm.connMap.Range(func(key, value interface{}) bool {
		conn := value.(*Conn)
		conns = append(conns, conn)
		return true
	})
	return conns
}

// RemoveConn 删除连接
func (cm *Server) RemoveConn(userId uint) {
	cm.connMap.Delete(userId)
	fmt.Printf("connection UserId=%d remove from Server\n", userId)
}

// AddConn r.conn.server.AddConn(userClaims.UserId, r.conn)
func (cm *Server) AddConn(userId uint, conn *Conn) {
	cm.connMap.Store(userId, conn)
	fmt.Printf("connection UserId=%d add to Server\n", userId)
}

// GetConn 根据userid获取相应的连接

func (cm *Server) GetConn(userId uint) *Conn {
	value, ok := cm.connMap.Load(userId)
	// 因为 sync.Map 的 Load 方法返回的 value 类型是 interface{}（空接口），不是具体的 *Conn。
	if ok {
		return value.(*Conn)
	}
	return nil
}

// SendMessageAll 进行本地推送
func (cm *Server) SendMessageAll(userId2Msg map[uint64][]byte) {
	var wg sync.WaitGroup
	ch := make(chan struct{}, 5) // 限制并发数
	for userId, data := range userId2Msg {
		ch <- struct{}{}
		wg.Add(1)
		go func(userId uint64, data []byte) {
			defer func() {
				<-ch
				wg.Done()
			}()
			conn := ConnManager.GetConn(uint(userId))
			if conn != nil {
				conn.SendMsg(uint(userId), data)
			}
		}(userId, data)
	}
	wg.Wait()
	close(ch)

}

// Stop 关闭服务
func (cm *Server) Stop() {
	fmt.Println("server stop ...")
	ch := make(chan struct{}, 1000) // 控制并发数
	var wg sync.WaitGroup
	connAll := cm.GetConnAll()
	for _, conn := range connAll {
		ch <- struct{}{}
		wg.Add(1)
		c := conn
		go func() {
			defer func() {
				wg.Done()
				<-ch
			}()
			c.Stop()
		}()
	}
	wg.Wait() // 先等所有任务完成
	close(ch) // 再关闭 channel

}
