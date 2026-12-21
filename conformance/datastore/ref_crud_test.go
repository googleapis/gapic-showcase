// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package datastore

import (
	"context"
	"errors"
	"fmt"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *referenceHarnessServer) AllocateIds(ctx context.Context, req *harnesspb.AllocateIdsHarnessRequest) (*harnesspb.AllocateIdsHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	keys := make([]*pb.Key, len(req.IncompleteKeys))
	for i, k := range req.IncompleteKeys {
		if err := refValidateKeyAncestors(k); err != nil {
			return &harnesspb.AllocateIdsHarnessResponse{Error: toRefClientError(err)}, nil
		}
		keys[i] = refResolveKey(c, k, req.NamespaceId)
	}
	resp := &pb.AllocateIdsResponse{}
	if err := c.callRPC(ctx, "allocateIds", &pb.AllocateIdsRequest{
		ProjectId:      c.projectID,
		DatabaseId:     c.databaseID,
		Keys:           keys,
		RequestOptions: RequestOptionsToPB(req.RequestOptions),
	}, resp); err != nil {
		return &harnesspb.AllocateIdsHarnessResponse{Error: toRefClientError(err)}, nil
	}
	out := make([]*harnesspb.KeySpec, len(resp.Keys))
	for i, k := range resp.Keys {
		out[i] = refOutputKey(c, k)
	}
	return &harnesspb.AllocateIdsHarnessResponse{AllocatedKeys: out}, nil
}

func (s *referenceHarnessServer) ReserveIds(ctx context.Context, req *harnesspb.ReserveIdsHarnessRequest) (*harnesspb.ReserveIdsHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	var keys []*pb.Key
	if req.SequentialCount > 0 {
		start := refResolveKey(c, req.SequentialStartKey, req.NamespaceId)
		if start == nil || len(start.Path) == 0 {
			return &harnesspb.ReserveIdsHarnessResponse{Error: toRefClientError(errors.New("sequential_start_key required"))}, nil
		}
		baseID := start.Path[len(start.Path)-1].GetId()
		for i := int64(0); i < req.SequentialCount; i++ {
			k := proto.Clone(start).(*pb.Key)
			k.Path[len(k.Path)-1].IdType = &pb.Key_PathElement_Id{Id: baseID + i}
			keys = append(keys, k)
		}
	} else {
		for _, k := range req.Keys {
			keys = append(keys, refResolveKey(c, k, req.NamespaceId))
		}
	}
	if err := c.callIdempotent(ctx, "reserveIds", nil, &pb.ReserveIdsRequest{
		ProjectId:      c.projectID,
		DatabaseId:     c.databaseID,
		Keys:           keys,
		RequestOptions: RequestOptionsToPB(req.RequestOptions),
	}, &pb.ReserveIdsResponse{}); err != nil {
		return &harnesspb.ReserveIdsHarnessResponse{Error: toRefClientError(err)}, nil
	}
	return &harnesspb.ReserveIdsHarnessResponse{}, nil
}

func (s *referenceHarnessServer) Get(ctx context.Context, req *harnesspb.GetHarnessRequest) (*harnesspb.GetHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if err := refValidateCompleteKey(req.Key); err != nil {
		return &harnesspb.GetHarnessResponse{Error: toRefClientError(err)}, nil
	}
	wireKey := refResolveKey(c, req.Key, req.NamespaceId)
	found, readTime, err := refLookup(ctx, c, []*pb.Key{wireKey}, req.ReadSpec, req.PropertyMask, req.RequestOptions)
	if err != nil {
		return &harnesspb.GetHarnessResponse{Error: toRefClientError(err)}, nil
	}
	return &harnesspb.GetHarnessResponse{Result: found[0], ReadTime: readTime}, nil
}

func (s *referenceHarnessServer) GetMulti(ctx context.Context, req *harnesspb.GetMultiHarnessRequest) (*harnesspb.GetMultiHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	keys := make([]*pb.Key, len(req.Keys))
	for i, k := range req.Keys {
		if err := refValidateCompleteKey(k); err != nil {
			return &harnesspb.GetMultiHarnessResponse{Error: toRefClientError(err)}, nil
		}
		keys[i] = refResolveKey(c, k, req.NamespaceId)
	}
	found, readTime, err := refLookup(ctx, c, keys, req.ReadSpec, req.PropertyMask, req.RequestOptions)
	if err != nil {
		return &harnesspb.GetMultiHarnessResponse{Error: toRefClientError(err)}, nil
	}
	return &harnesspb.GetMultiHarnessResponse{Results: found, ReadTime: readTime}, nil
}

func refLookup(ctx context.Context, c *refClient, reqKeys []*pb.Key, rs *harnesspb.ReadSpec, pm *harnesspb.PropertyMaskSpec, ro *harnesspb.RequestOptionsSpec) ([]*harnesspb.FoundEntity, *timestamppb.Timestamp, error) {
	dedupKeys := make([]*pb.Key, 0, len(reqKeys))
	seen := make(map[string]bool, len(reqKeys))
	reqCanon := make([]string, len(reqKeys))
	for i, k := range reqKeys {
		ck := refCanonicalKey(c, k)
		reqCanon[i] = ck
		if !seen[ck] {
			seen[ck] = true
			dedupKeys = append(dedupKeys, k)
		}
	}

	_, maxDeferred, _ := refEffectivePolicy(nil, c.policy)
	resultsByKey := make(map[string]*harnesspb.FoundEntity, len(seen))
	pending := dedupKeys
	var lastReadTime *timestamppb.Timestamp

	for round := 0; len(pending) > 0; round++ {
		if round >= maxDeferred {
			return nil, nil, &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_EXHAUSTED, msg: "exceeded max deferred lookup rounds"}
		}
		resp := &pb.LookupResponse{}
		err := c.callIdempotent(ctx, "lookup", nil, &pb.LookupRequest{
			ProjectId:      c.projectID,
			DatabaseId:     c.databaseID,
			ReadOptions:    ReadSpecToPB(rs),
			PropertyMask:   PropertyMaskToPB(pm),
			Keys:           pending,
			RequestOptions: RequestOptionsToPB(ro),
		}, resp)
		if err != nil {
			return nil, nil, err
		}
		if resp.ReadTime != nil {
			lastReadTime = resp.ReadTime
		}
		pendingMap := make(map[string]bool, len(pending))
		for _, pk := range pending {
			pendingMap[refCanonicalKey(c, pk)] = true
		}
		for _, er := range resp.Found {
			ck := refCanonicalKey(c, er.GetEntity().GetKey())
			if !pendingMap[ck] {
				return nil, nil, &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, msg: fmt.Sprintf("server returned unrequested found key %q", ck)}
			}
			resultsByKey[ck] = &harnesspb.FoundEntity{
				Found:  true,
				Entity: refOutputEntity(c, er.Entity),
				Metadata: &harnesspb.EntityMetadata{
					Version:    er.Version,
					CreateTime: er.CreateTime,
					UpdateTime: er.UpdateTime,
					Cursor:     er.Cursor,
				},
			}
		}
		for _, er := range resp.Missing {
			ck := refCanonicalKey(c, er.GetEntity().GetKey())
			if !pendingMap[ck] {
				return nil, nil, &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, msg: fmt.Sprintf("server returned unrequested missing key %q", ck)}
			}
			resultsByKey[ck] = &harnesspb.FoundEntity{Found: false, MissingVersion: er.Version}
		}
		nextPending := make([]*pb.Key, 0, len(resp.Deferred))
		for _, dk := range resp.Deferred {
			ck := refCanonicalKey(c, dk)
			if !pendingMap[ck] {
				return nil, nil, &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, msg: fmt.Sprintf("server returned unrequested deferred key %q", ck)}
			}
			// Canonicalize empty partition on deferred key if missing project/db.
			resolvedDK := proto.Clone(dk).(*pb.Key)
			if resolvedDK.PartitionId == nil {
				resolvedDK.PartitionId = c.partition("")
			} else {
				if resolvedDK.PartitionId.ProjectId == "" {
					resolvedDK.PartitionId.ProjectId = c.projectID
				}
				if resolvedDK.PartitionId.DatabaseId == "" {
					resolvedDK.PartitionId.DatabaseId = c.databaseID
				}
			}
			nextPending = append(nextPending, resolvedDK)
		}
		pending = nextPending
	}

	out := make([]*harnesspb.FoundEntity, len(reqCanon))
	for i, ck := range reqCanon {
		r, ok := resultsByKey[ck]
		if !ok {
			return nil, nil, &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, msg: fmt.Sprintf("server omitted requested key %q from lookup response", ck)}
		}
		out[i] = r
	}
	return out, lastReadTime, nil
}

func (s *referenceHarnessServer) Put(ctx context.Context, req *harnesspb.PutHarnessRequest) (*harnesspb.PutHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if err := refValidateKeyAncestors(req.GetEntity().GetKey()); err != nil {
		return &harnesspb.PutHarnessResponse{Error: toRefClientError(err)}, nil
	}
	ent := refResolveEntity(c, req.Entity, req.NamespaceId)
	mut := &pb.Mutation{}
	if isIncompleteWireKey(ent.GetKey()) {
		mut.Operation = &pb.Mutation_Insert{Insert: ent}
	} else {
		mut.Operation = &pb.Mutation_Upsert{Upsert: ent}
	}
	for _, tr := range req.Transforms {
		mut.PropertyTransforms = append(mut.PropertyTransforms, PropertyTransformToPB(tr))
	}
	resp, err := refCommitSingle(ctx, c, []*pb.Mutation{mut}, req.RequestOptions)
	if err != nil {
		return &harnesspb.PutHarnessResponse{Error: toRefClientError(err)}, nil
	}
	wr := refWriteResult(c, resp, 0, ent.GetKey())
	return &harnesspb.PutHarnessResponse{Key: wr.Key, WriteResult: wr}, nil
}

func (s *referenceHarnessServer) Insert(ctx context.Context, req *harnesspb.InsertHarnessRequest) (*harnesspb.InsertHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if err := refValidateKeyAncestors(req.GetEntity().GetKey()); err != nil {
		return &harnesspb.InsertHarnessResponse{Error: toRefClientError(err)}, nil
	}
	ent := refResolveEntity(c, req.Entity, req.NamespaceId)
	resp, err := refCommitSingle(ctx, c, []*pb.Mutation{{Operation: &pb.Mutation_Insert{Insert: ent}}}, req.RequestOptions)
	if err != nil {
		return &harnesspb.InsertHarnessResponse{Error: toRefClientError(err)}, nil
	}
	wr := refWriteResult(c, resp, 0, ent.GetKey())
	return &harnesspb.InsertHarnessResponse{Key: wr.Key, WriteResult: wr}, nil
}

func (s *referenceHarnessServer) Update(ctx context.Context, req *harnesspb.UpdateHarnessRequest) (*harnesspb.UpdateHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if err := refValidateCompleteKey(req.GetEntity().GetKey()); err != nil {
		return &harnesspb.UpdateHarnessResponse{Error: toRefClientError(err)}, nil
	}
	ent := refResolveEntity(c, req.Entity, req.NamespaceId)
	resp, err := refCommitSingle(ctx, c, []*pb.Mutation{{Operation: &pb.Mutation_Update{Update: ent}}}, req.RequestOptions)
	if err != nil {
		return &harnesspb.UpdateHarnessResponse{Error: toRefClientError(err)}, nil
	}
	return &harnesspb.UpdateHarnessResponse{WriteResult: refWriteResult(c, resp, 0, ent.GetKey())}, nil
}

func (s *referenceHarnessServer) Delete(ctx context.Context, req *harnesspb.DeleteHarnessRequest) (*harnesspb.DeleteHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	muts := make([]*pb.Mutation, len(req.Keys))
	keys := make([]*pb.Key, len(req.Keys))
	for i, k := range req.Keys {
		if err := refValidateCompleteKey(k); err != nil {
			return &harnesspb.DeleteHarnessResponse{Error: toRefClientError(err)}, nil
		}
		keys[i] = refResolveKey(c, k, req.NamespaceId)
		muts[i] = &pb.Mutation{Operation: &pb.Mutation_Delete{Delete: keys[i]}}
	}
	resp, err := refCommitSingle(ctx, c, muts, req.RequestOptions)
	if err != nil {
		return &harnesspb.DeleteHarnessResponse{Error: toRefClientError(err)}, nil
	}
	wrs := make([]*harnesspb.WriteResultSpec, len(muts))
	for i := range muts {
		wrs[i] = refWriteResult(c, resp, i, keys[i])
	}
	return &harnesspb.DeleteHarnessResponse{WriteResults: wrs}, nil
}

func (s *referenceHarnessServer) Mutate(ctx context.Context, req *harnesspb.MutateHarnessRequest) (*harnesspb.MutateHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	muts, err := refMutationsFromSpec(c, req.Mutations, req.NamespaceId)
	if err != nil {
		return &harnesspb.MutateHarnessResponse{Error: toRefClientError(err)}, nil
	}
	resp, err := refCommitSingle(ctx, c, muts, req.RequestOptions)
	if err != nil {
		return &harnesspb.MutateHarnessResponse{Error: toRefClientError(err)}, nil
	}
	out := make([]*harnesspb.MutationResultSpec, len(muts))
	for i := range muts {
		out[i] = refMutationResult(c, resp, i, nil)
	}
	return &harnesspb.MutateHarnessResponse{Results: out, CommitTime: resp.CommitTime, IndexUpdates: resp.IndexUpdates}, nil
}

func (s *referenceHarnessServer) RoundTripModify(ctx context.Context, req *harnesspb.RoundTripModifyHarnessRequest) (*harnesspb.RoundTripModifyHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	lResp := &pb.LookupResponse{}
	if err := c.callIdempotent(ctx, "lookup", nil, &pb.LookupRequest{
		ProjectId:  c.projectID,
		DatabaseId: c.databaseID,
		Keys:       []*pb.Key{refResolveKey(c, req.Key, "")},
	}, lResp); err != nil {
		return &harnesspb.RoundTripModifyHarnessResponse{Error: toRefClientError(err)}, nil
	}
	if len(lResp.Found) == 0 || lResp.Found[0].Entity == nil {
		return &harnesspb.RoundTripModifyHarnessResponse{Error: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, Message: "RoundTripModify entity not found"}}, nil
	}
	wireEnt := proto.Clone(lResp.Found[0].Entity).(*pb.Entity)
	readSpec := refOutputEntity(c, wireEnt)

	for k, v := range req.ReplaceProperties {
		if wireEnt.Properties == nil {
			wireEnt.Properties = map[string]*pb.Value{}
		}
		wireEnt.Properties[k] = ValueToPB(v)
	}
	stripMeaning18PB(wireEnt)

	if _, err := refCommitSingle(ctx, c, []*pb.Mutation{{Operation: &pb.Mutation_Upsert{Upsert: wireEnt}}}, nil); err != nil {
		return &harnesspb.RoundTripModifyHarnessResponse{ReadEntity: readSpec, Error: toRefClientError(err)}, nil
	}
	return &harnesspb.RoundTripModifyHarnessResponse{ReadEntity: readSpec}, nil
}

func refMutationsFromSpec(c *refClient, specs []*harnesspb.MutationSpec, ns string) ([]*pb.Mutation, error) {
	muts := make([]*pb.Mutation, 0, len(specs))
	for _, m := range specs {
		pm := MutationSpecToPB(m)
		switch op := pm.Operation.(type) {
		case *pb.Mutation_Insert:
			if err := refValidateKeyAncestors(m.GetEntity().GetKey()); err != nil {
				return nil, err
			}
			op.Insert = refResolveEntity(c, m.Entity, ns)
		case *pb.Mutation_Upsert:
			if err := refValidateKeyAncestors(m.GetEntity().GetKey()); err != nil {
				return nil, err
			}
			ent := refResolveEntity(c, m.Entity, ns)
			if isIncompleteWireKey(ent.GetKey()) {
				pm.Operation = &pb.Mutation_Insert{Insert: ent}
			} else {
				op.Upsert = ent
			}
		case *pb.Mutation_Update:
			if err := refValidateCompleteKey(m.GetEntity().GetKey()); err != nil {
				return nil, err
			}
			op.Update = refResolveEntity(c, m.Entity, ns)
		case *pb.Mutation_Delete:
			dk := m.DeleteKey
			if dk == nil && m.Entity != nil {
				dk = m.Entity.Key
			}
			if err := refValidateCompleteKey(dk); err != nil {
				return nil, err
			}
			op.Delete = refResolveKey(c, dk, ns)
		}
		muts = append(muts, pm)
	}
	return muts, nil
}

func refCommitSingle(ctx context.Context, c *refClient, muts []*pb.Mutation, ro *harnesspb.RequestOptionsSpec) (*pb.CommitResponse, error) {
	resp := &pb.CommitResponse{}
	err := c.callRPC(ctx, "commit", &pb.CommitRequest{
		ProjectId:      c.projectID,
		DatabaseId:     c.databaseID,
		Mode:           pb.CommitRequest_NON_TRANSACTIONAL,
		Mutations:      muts,
		RequestOptions: RequestOptionsToPB(ro),
	}, resp)
	return resp, err
}

func refMutationResult(c *refClient, resp *pb.CommitResponse, idx int, fallback *pb.Key) *harnesspb.MutationResultSpec {
	if resp == nil || idx >= len(resp.MutationResults) || resp.MutationResults[idx] == nil {
		return &harnesspb.MutationResultSpec{Key: refOutputKey(c, fallback)}
	}
	mr := resp.MutationResults[idx]
	k := mr.Key
	if k == nil {
		k = fallback
	}
	var tr []*harnesspb.ValueSpec
	for _, v := range mr.TransformResults {
		tr = append(tr, refOutputValue(c, v))
	}
	return &harnesspb.MutationResultSpec{
		Key:              refOutputKey(c, k),
		Version:          mr.Version,
		CreateTime:       mr.CreateTime,
		UpdateTime:       mr.UpdateTime,
		ConflictDetected: mr.ConflictDetected,
		TransformResults: tr,
	}
}

func refWriteResult(c *refClient, resp *pb.CommitResponse, idx int, fallback *pb.Key) *harnesspb.WriteResultSpec {
	mr := refMutationResult(c, resp, idx, fallback)
	return &harnesspb.WriteResultSpec{
		Key:            mr.Key,
		MutationResult: mr,
		CommitTime:     resp.GetCommitTime(),
		IndexUpdates:   resp.GetIndexUpdates(),
	}
}

func stripMeaning18PB(e *pb.Entity) {
	if e == nil {
		return
	}
	for _, v := range e.Properties {
		stripMeaning18ValuePB(v)
	}
}

func stripMeaning18ValuePB(v *pb.Value) {
	if v == nil {
		return
	}
	if v.Meaning == 18 {
		v.Meaning = 0
	}
	if ev := v.GetEntityValue(); ev != nil {
		stripMeaning18PB(ev)
	}
	if av := v.GetArrayValue(); av != nil {
		for _, el := range av.Values {
			stripMeaning18ValuePB(el)
		}
	}
}
