package listeners

import (
	"context"
	"fmt"
	"kolsnipe/internal/logger"
	"kolsnipe/internal/storage"
)

type ChannelManager struct {
	sourceRepo SourceRepo
	channels   []int64
}

func NewChannelManager(sourceRepo *storage.SourceRepository) *ChannelManager {
	return &ChannelManager{
		sourceRepo: sourceRepo,
		channels:   make([]int64, 0),
	}
}

func (cm *ChannelManager) LoadAll() error {
	sources, err := cm.sourceRepo.GetSources(context.Background())
	if err != nil {
		logger.Errorf("failed to load channels: %v", err)
		return err
	}
	logger.Debugf("loaded %d channels", len(sources))

	for _, src := range sources {
		var chatID int64
		if _, err := fmt.Sscanf(src.SourceID, "%d", &chatID); err == nil {
			cm.channels = append(cm.channels, chatID)
		}
	}

	return nil
}

func (cm *ChannelManager) Add(sourceID string) {
	var chatID int64
	if _, err := fmt.Sscanf(sourceID, "%d", &chatID); err == nil {
		cm.channels = append(cm.channels, chatID)
		logger.Debugf("channel added: %d", chatID)
	}
}

func (cm *ChannelManager) Remove(sourceID int64) {
	for i := 0; i < len(cm.channels); i++ {
		if cm.channels[i] == sourceID {
			cm.channels = append(cm.channels[:i], cm.channels[i+1:]...)
		}
	}
}

func (cm *ChannelManager) Exists(chatID int64) bool {
	for i := 0; i < len(cm.channels); i++ {
		if cm.channels[i] == chatID {
			return true
		}
	}
	return false
}
