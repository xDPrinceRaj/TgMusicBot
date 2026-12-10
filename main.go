/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package main

import (
	"context"
	"fmt"
	"github.com/xdprinceraj/tgmusic/internal/bot"
	"github.com/xdprinceraj/tgmusic/internal/calls"
	"github.com/xdprinceraj/tgmusic/internal/cleanup"
	"github.com/xdprinceraj/tgmusic/internal/config"
	"github.com/xdprinceraj/tgmusic/internal/db"
	"github.com/xdprinceraj/tgmusic/internal/disk"
	"github.com/xdprinceraj/tgmusic/internal/downloader"
	"github.com/xdprinceraj/tgmusic/ntgcalls"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"time"

	"github.com/AshokShau/gotdbot"
)

//go:generate go run github.com/AshokShau/gotdbot/scripts/tools

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if err := config.LoadEnv(); err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	downloadsDir, err := filepath.Abs(config.DownloadsDir)
	if err != nil {
		return fmt.Errorf("resolve downloads directory: %w", err)
	}
	diskContext, stopDisk := context.WithCancel(context.Background())
	defer stopDisk()
	disk.Start(diskContext, downloadsDir)

	if err := db.InitDatabase(); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	tdDir := "td"
	_ = os.Remove(tdDir)
	manager := gotdbot.NewClientManager("")
	defer calls.Calls.StopAllClients()
	clientConfig := gotdbot.DefaultClientConfig()
	clientConfig.AutoRetry = &gotdbot.AutoRetry{
		ChatNotFound: true,
		MaxFloodWait: 5 * time.Second,
	}

	clientConfig.DatabaseDirectory = tdDir
	clientConfig.ParseMode = gotdbot.ParseModeHTML
	clientConfig.FilesDirectory = filepath.Join(downloadsDir, "main")
	client, err := manager.RegisterClient(config.ApiId, config.ApiHash, config.Token, clientConfig)
	if err != nil {
		return fmt.Errorf("register bot client: %w", err)
	}

	if config.DlBotToken != "" {
		dlClientConfig := gotdbot.DefaultClientConfig()
		dlClientConfig.AutoRetry = &gotdbot.AutoRetry{
			ChatNotFound: true,
		}

		dlClientConfig.DatabaseDirectory = tdDir + "_dl"
		dlClientConfig.FilesDirectory = filepath.Join(downloadsDir, "dl")
		_ = os.Remove(dlClientConfig.DatabaseDirectory)

		dlClient, err := manager.RegisterClient(config.ApiId, config.ApiHash, config.DlBotToken, dlClientConfig)
		if err != nil {
			client.Logger.Warnf("failed to register dl client: %s", err.Error())
			downloader.DlBot = client
		} else {
			downloader.DlBot = dlClient
			dlClient.Logger.Infof("dl client registered")
		}
	}

	for i, session := range config.SessionStrings {
		err = calls.Calls.StartClient(config.ApiId, config.ApiHash, session, fmt.Sprintf("_%d", i))
		if err != nil {
			return fmt.Errorf("start assistant %d: %w", i+1, err)
		}
	}

	calls.Calls.RegisterHandlers(client)
	cleanupScheduler, stopCleanup := cleanup.Start(client)
	defer stopCleanup()
	bot.LoadModules(client, cleanupScheduler.CancelChat)
	msg := fmt.Sprintf("Bot started\nNtgCalls %s", ntgcalls.Version())
	client.Logger.Info(msg)
	_, _ = client.SendMessage(config.LoggerId, msg, nil)
	manager.Idle()
	client.Logger.Info("The bot is shutting down...")
	return nil
}
