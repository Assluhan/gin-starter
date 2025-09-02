package queue

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
	"github.com/streadway/amqp"
)

// RabbitMQ RabbitMQ连接管理器
type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  *config.RabbitMQConfig
}

// NewRabbitMQ 创建RabbitMQ连接管理器
func NewRabbitMQ(cfg *config.RabbitMQConfig) (*RabbitMQ, error) {
	if !cfg.Enabled {
		return nil, fmt.Errorf("RabbitMQ未启用")
	}

	rabbitmq := &RabbitMQ{
		config: cfg,
	}

	if err := rabbitmq.connect(); err != nil {
		return nil, err
	}

	return rabbitmq, nil
}

// connect 建立连接
func (r *RabbitMQ) connect() error {
	url := fmt.Sprintf("amqp://%s:%s@%s:%d%s",
		r.config.Username,
		r.config.Password,
		r.config.Host,
		r.config.Port,
		r.config.VHost)

	conn, err := amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("连接RabbitMQ失败: %w", err)
	}

	r.conn = conn

	// 创建通道
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("创建RabbitMQ通道失败: %w", err)
	}

	r.channel = ch

	// 设置QoS
	err = ch.Qos(
		r.config.PrefetchCount, // prefetch count
		0,                      // prefetch size
		false,                  // global
	)
	if err != nil {
		return fmt.Errorf("设置QoS失败: %w", err)
	}

	logger.Info("RabbitMQ连接成功")
	return nil
}

// reconnect 重连
func (r *RabbitMQ) reconnect() error {
	logger.Warn("RabbitMQ重连中...")
	
	if err := r.Close(); err != nil {
		logger.Errorf("关闭RabbitMQ连接失败: %v", err)
	}

	// 等待一段时间后重连
	time.Sleep(time.Duration(r.config.ReconnectInterval) * time.Millisecond)

	return r.connect()
}

// Close 关闭连接
func (r *RabbitMQ) Close() error {
	var errs []error

	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			errs = append(errs, fmt.Errorf("关闭通道失败: %w", err))
		}
	}

	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("关闭连接失败: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("关闭RabbitMQ连接时发生错误: %v", errs)
	}

	return nil
}

// DeclareQueue 声明队列
func (r *RabbitMQ) DeclareQueue(name string, durable, autoDelete, exclusive bool) error {
	_, err := r.channel.QueueDeclare(
		name,       // name
		durable,    // durable
		autoDelete, // auto-deleted
		exclusive,  // exclusive
		false,      // no-wait
		nil,        // arguments
	)
	return err
}

// DeclareExchange 声明交换机
func (r *RabbitMQ) DeclareExchange(name, kind string, durable, autoDelete, internal bool) error {
	return r.channel.ExchangeDeclare(
		name,       // name
		kind,       // type
		durable,    // durable
		autoDelete, // auto-deleted
		internal,   // internal
		false,      // no-wait
		nil,        // arguments
	)
}

// BindQueue 绑定队列到交换机
func (r *RabbitMQ) BindQueue(queueName, routingKey, exchangeName string) error {
	return r.channel.QueueBind(
		queueName,    // queue name
		routingKey,   // routing key
		exchangeName, // exchange
		false,        // no-wait
		nil,          // arguments
	)
}

// Publish 发布消息
func (r *RabbitMQ) Publish(exchange, routingKey string, mandatory, immediate bool, msg amqp.Publishing) error {
	return r.channel.Publish(
		exchange,   // exchange
		routingKey, // routing key
		mandatory,  // mandatory
		immediate,  // immediate
		msg,        // msg
	)
}

// PublishToQueue 发布消息到队列
func (r *RabbitMQ) PublishToQueue(queueName string, body []byte) error {
	return r.channel.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        body,
		},
	)
}

// Consume 消费消息
func (r *RabbitMQ) Consume(queueName, consumer string, autoAck, exclusive, noLocal, noWait bool) (<-chan amqp.Delivery, error) {
	return r.channel.Consume(
		queueName, // queue
		consumer,  // consumer
		autoAck,   // auto-ack
		exclusive, // exclusive
		noLocal,   // no-local
		noWait,    // no-wait
		nil,       // args
	)
}

// GetChannel 获取通道
func (r *RabbitMQ) GetChannel() *amqp.Channel {
	return r.channel
}

// GetConnection 获取连接
func (r *RabbitMQ) GetConnection() *amqp.Connection {
	return r.conn
}

// IsConnected 检查是否连接
func (r *RabbitMQ) IsConnected() bool {
	return r.conn != nil && !r.conn.IsClosed()
}

// 全局RabbitMQ实例
var defaultRabbitMQ *RabbitMQ

// InitRabbitMQ 初始化RabbitMQ
func InitRabbitMQ(cfg *config.RabbitMQConfig) error {
	var err error
	defaultRabbitMQ, err = NewRabbitMQ(cfg)
	return err
}

// GetRabbitMQ 获取RabbitMQ实例
func GetRabbitMQ() *RabbitMQ {
	return defaultRabbitMQ
}

// CloseRabbitMQ 关闭RabbitMQ连接
func CloseRabbitMQ() error {
	if defaultRabbitMQ != nil {
		return defaultRabbitMQ.Close()
	}
	return nil
}
