// SPDX-FileCopyrightText: 2022 Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0

package drsm

import (
	"fmt"
	"sync"

	"github.com/TOSSI-Foundation/Tossi-libs/util/logger"
)

type DbInfo struct {
	Url  string
	Name string
}

type PodId struct {
	PodName     string `bson:"podName,omitempty" json:"podName,omitempty"`
	PodInstance string `bson:"podInstance,omitempty" json:"podInstance,omitempty"`
	PodIp       string `bson:"podIp,omitempty" json:"podIp,omitempty"`
}

type DrsmMode int

var mutex sync.Mutex

const (
	ResourceClient DrsmMode = iota + 0
	ResourceDemux
)

type Options struct {
	ResourceValidCb func(int32) bool
	IpPool          map[string]string
	Mode            DrsmMode
	ResIdSize       int32
}

type DrsmInterface interface {
	AllocateInt32ID() (int32, error)
	ReleaseInt32ID(id int32) error
	FindOwnerInt32ID(id int32) (*PodId, error)
	DeletePod(string)
}

func InitDRSM(sharedPoolName string, myid PodId, db DbInfo, opt *Options) (DrsmInterface, error) {
	logger.DrsmLog.Infow("Client id", "myid", logger.Text(myid))

	d := &Drsm{
		sharedPoolName: sharedPoolName,
		clientId:       myid,
		db:             db,
		mode:           ResourceClient,
	}

	if err := d.ConstuctDrsm(opt); err != nil {
		return nil, err
	}

	return d, nil
}

func (d *Drsm) AllocateInt32ID() (int32, error) {
	mutex.Lock()
	defer mutex.Unlock()
	if d.mode == ResourceDemux {
		logger.DrsmLog.Errorw("Demux mode can not allocate Resource index")
		err := fmt.Errorf("demux mode does not allow Resource Id allocation")
		return 0, err
	}
	for _, c := range d.localChunkTbl {
		if len(c.FreeIds) > 0 {
			return c.AllocateIntID()
		}
	}
	// None of the Chunk has freeIds. Allocate new Chunk
	c, err := d.GetNewChunk()
	if err != nil {
		logger.DrsmLog.Errorw("Failed to allocate new Chunk")
		err := fmt.Errorf("failed to allocate new Chunk")
		return 0, err
	}
	return c.AllocateIntID()
}

func (d *Drsm) ReleaseInt32ID(id int32) error {
	mutex.Lock()
	defer mutex.Unlock()
	if d.mode == ResourceDemux {
		logger.DrsmLog.Debugw("Demux mode can not release Resource index")
		err := fmt.Errorf("demux mode does not allow Resource Id allocation")
		return err
	}

	chunkId := id >> 10
	chunk, found := d.localChunkTbl[chunkId]
	if found {
		chunk.ReleaseIntID(id)
		logger.DrsmLog.Debugw("Id released", "id", logger.Lazy(id))
		return nil
	} else {
		chunk, found := d.scanChunks[chunkId]
		if found {
			chunk.ReleaseIntID(id)
			return nil
		}
	}
	logger.DrsmLog.Errorw("Failed to release id", "id", logger.Text(id))
	return fmt.Errorf("unknown Id")
}

func (d *Drsm) FindOwnerInt32ID(id int32) (*PodId, error) {
	d.globalChunkTblMutex.Lock()
	defer d.globalChunkTblMutex.Unlock()
	chunkId := id >> 10
	chunk, found := d.globalChunkTbl[chunkId]
	if found {
		podId := chunk.GetOwner()
		return podId, nil
	}
	logger.DrsmLog.Errorw("Failed to find POD owner for Id", "id", logger.Text(id))
	return nil, fmt.Errorf("unknown Id")
}
