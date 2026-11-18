// SPDX-FileCopyrightText: 2022 Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0
package drsm

import (
	"fmt"

	"github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (d *Drsm) podDownDetected() {
	logger.DrsmLog.Infow("Started Pod Down goroutine")
	for p := range d.podDown {
		logger.DrsmLog.Infow("Pod Down detected", "p", logger.Text(p))
		// Given Pod find out current Chunks owned by this POD
		ids, owner := d.podChunkIds(p)
		for _, k := range ids {
			d.globalChunkTblMutex.Lock()
			c, found := d.globalChunkTbl[k]
			d.globalChunkTblMutex.Unlock()
			logger.DrsmLog.Debugw("Found chunk", "found", logger.Lazy(found), "c", logger.Lazy(c))
			if found {
				go c.claimChunk(d, owner)
			}
		}
	}
}

func (c *chunk) claimChunk(d *Drsm, curOwner string) {
	// Need optimization
	if d.mode != ResourceClient {
		logger.DrsmLog.Infow("ID block claim skipped: demux mode")
		return
	}
	// try to claim. If success then notification will update owner.
	logger.DrsmLog.Debugw("ClaimChunk started")
	docId := fmt.Sprintf("chunkid-%d", c.Id)
	update := bson.M{fieldID: docId, fieldType: docTypeChunk, fieldPodID: d.clientId.PodName, fieldPodInstance: d.clientId.PodInstance, fieldPodIP: d.clientId.PodIp}
	filter := bson.M{fieldID: docId, fieldPodID: curOwner}
	updated := d.mongo.RestfulAPIPutOnly(d.sharedPoolName, filter, update)
	if updated == nil {
		// TODO : don't add to local pool yet. We can add it only if scan is done.
		logger.DrsmLog.Infow("ID block claimed", "block", c.Id)
		c.setOwnerAddress(d.clientId.PodName, d.clientId.PodIp)
		go c.scanChunk(d)
	} else {
		// no problem, some other POD successfully claimed this chunk
		logger.DrsmLog.Infow("ID block claim failed", "block", c.Id)
	}
}
