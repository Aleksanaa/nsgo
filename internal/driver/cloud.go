package driver

import "sync"

// cloudBridge is how package cloud reaches the Android runtime's Google Play Games saved games bridge outside any surface, mirroring Recordings and LiveUpdates: JSON commands go to the connected backend, reports wait for package cloud's handler, and disconnecting wakes pending cloud calls.
var cloudBridge struct {
	sync.Mutex
	send         func([]byte)
	hear         func([]byte)
	reports      [][]byte
	onDisconnect func()
}

// SendCloudStorage sends package cloud's msg to the connected Android runtime. It reports false without sending when no bridge is connected.
func SendCloudStorage(msg []byte) bool {
	cloudBridge.Lock()
	send := cloudBridge.send
	cloudBridge.Unlock()
	if send == nil {
		return false
	}
	send(msg)
	return true
}

// ConnectCloudStorage registers the Android backend's sender for package cloud messages. A nil send disconnects it and notifies package cloud so pending requests fail instead of blocking.
func ConnectCloudStorage(send func([]byte)) {
	cloudBridge.Lock()
	var onDisconnect func()
	if send == nil {
		onDisconnect = cloudBridge.onDisconnect
	}
	cloudBridge.send = send
	cloudBridge.Unlock()
	if onDisconnect != nil {
		onDisconnect()
	}
}

// OnCloudStorageDisconnect registers package cloud's handler for bridge disconnects.
func OnCloudStorageDisconnect(fn func()) {
	cloudBridge.Lock()
	cloudBridge.onDisconnect = fn
	cloudBridge.Unlock()
}

// CloudStorageConnected reports whether a cloud storage runtime bridge is connected.
func CloudStorageConnected() bool {
	cloudBridge.Lock()
	defer cloudBridge.Unlock()
	return cloudBridge.send != nil
}

// HearCloudStorage registers package cloud's handler for runtime reports, delivering any queued reports first.
func HearCloudStorage(fn func([]byte)) {
	cloudBridge.Lock()
	var reports [][]byte
	if fn != nil {
		reports, cloudBridge.reports = cloudBridge.reports, nil
	}
	cloudBridge.hear = fn
	cloudBridge.Unlock()
	for _, r := range reports {
		fn(r)
	}
}

// ReportCloudStorage hands a runtime report to package cloud.
func ReportCloudStorage(report []byte) {
	cloudBridge.Lock()
	hear := cloudBridge.hear
	if hear == nil {
		cloudBridge.reports = append(cloudBridge.reports, report)
	}
	cloudBridge.Unlock()
	if hear != nil {
		hear(report)
	}
}
