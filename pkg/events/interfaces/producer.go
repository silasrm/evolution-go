package producer_interfaces

type Producer interface {
	Produce(queueName string, payload []byte, webhookUrl string, userID string) error
	CreateGlobalQueues() error
}

type WebhookResult struct {
	URL        string
	Success    bool
	StatusCode int
	Attempts   int
	Error      string
}

// WebhookCallbackProducer é implementado por produtores que conseguem
// reportar o resultado da entrega HTTP do webhook.
type WebhookCallbackProducer interface {
	ProduceWithCallback(queueName string, payload []byte, webhookUrl string, userID string, cb func(WebhookResult)) error
}
