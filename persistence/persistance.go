package persistence

import (
	"context"
	"jrpg-gang/auth"
	"jrpg-gang/domain"
	"jrpg-gang/persistence/model"
	"jrpg-gang/util"
	"sync"
	"time"

	"github.com/jellydator/ttlcache/v3"
)

type PersistenceConfig struct {
	MongoDBConfig              MongoDBConfig `json:"mongoDBConfig"`
	PersistenceCacheTimeoutMin int64
}

type Persistence struct {
	mu                   sync.RWMutex
	rndGen               *util.RndGen
	config               PersistenceConfig
	db                   *MongoDB
	userEmailToAuthToken map[model.UserEmail]auth.AuthenticationToken
	usersAuthCache       *ttlcache.Cache[auth.AuthenticationToken, *model.UserModel]
}

func NewPersistence(config PersistenceConfig) *Persistence {
	p := &Persistence{}
	p.config = config
	p.rndGen = util.NewRndGen()
	p.userEmailToAuthToken = map[model.UserEmail]auth.AuthenticationToken{}
	p.usersAuthCache = ttlcache.New(
		ttlcache.WithTTL[auth.AuthenticationToken, *model.UserModel](time.Duration(config.PersistenceCacheTimeoutMin) * time.Minute),
	)
	p.usersAuthCache.OnEviction(p.onUserAuthCacheEviction)
	go p.usersAuthCache.Start()
	p.db = NewMongoDB(config.MongoDBConfig)
	return p
}

func (p *Persistence) AddUserToAuthCache(userModel *model.UserModel) auth.AuthenticationToken {
	p.mu.Lock()
	defer p.mu.Unlock()
	if oldToken, ok := p.userEmailToAuthToken[userModel.Email]; ok {
		p.usersAuthCache.Delete(oldToken)
	}
	token := auth.AuthenticationToken(util.ShortUUID())
	p.userEmailToAuthToken[userModel.Email] = token
	p.usersAuthCache.Set(token, userModel, ttlcache.DefaultTTL)
	return token
}

func (p *Persistence) GetUserFromAuthCache(token auth.AuthenticationToken) (*model.UserModel, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	item := p.usersAuthCache.Get(token)
	if item == nil || item.IsExpired() {
		return nil, false
	}
	return item.Value(), true
}

func (p *Persistence) SetUserInfoToAuthCache(token auth.AuthenticationToken, nickname string, class domain.UnitClass, unit *domain.Unit) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	item := p.usersAuthCache.Get(token)
	if item == nil || item.IsExpired() {
		return false
	}
	model := item.Value()
	if model.Units == nil {
		model.Units = map[domain.UnitClass]*domain.Unit{}
	}
	model.Nickname = nickname
	model.Class = class
	model.Units[class] = unit
	return true
}

func (p *Persistence) RemoveUserFromAuthCache(token auth.AuthenticationToken) {
	p.mu.Lock()
	defer p.mu.Unlock()
	item := p.usersAuthCache.Get(token)
	if item != nil {
		email := item.Value().Email
		delete(p.userEmailToAuthToken, email)
		p.usersAuthCache.Delete(token)
	}
}

func (p *Persistence) onUserAuthCacheEviction(ctx context.Context, reason ttlcache.EvictionReason, item *ttlcache.Item[auth.AuthenticationToken, *model.UserModel]) {
	if reason != ttlcache.EvictionReasonDeleted {
		p.mu.Lock()
		defer p.mu.Unlock()
		email := item.Value().Email
		delete(p.userEmailToAuthToken, email)
	}
}

func (p *Persistence) HasUserWithNickname(nickname string) bool {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	user, ok := p.db.UsersRepository.FindByNickname(ctx, nickname)
	return user != nil && ok
}

func (p *Persistence) GetUserByEmail(email model.UserEmail) *model.UserModel {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	user, ok := p.db.UsersRepository.FindByEmail(ctx, email)
	if !ok {
		return nil
	}
	return user
}

func (p *Persistence) GetOrCreateUser(credentials auth.UserCredentials) *model.UserModel {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	user, ok := p.db.UsersRepository.FindByEmail(ctx, model.UserEmail(credentials.Email))
	if !ok {
		return nil
	}
	if user != nil {
		user.Picture = credentials.Picture
		return user
	}
	userToPersist := &model.UserModel{
		Email:   model.UserEmail(credentials.Email),
		Picture: credentials.Picture,
	}
	id, ok := p.db.UsersRepository.InsertOne(ctx, userToPersist)
	if !ok {
		return nil
	}
	user, ok = p.db.UsersRepository.FindOneById(ctx, id, &model.UserModel{})
	if !ok {
		return nil
	}
	return user
}

func (p *Persistence) UpdateUser(user *model.UserModel) bool {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	updated, ok := p.db.UsersRepository.UpdateOneWithUnit(ctx, user)
	return updated != 0 && ok
}

func (p *Persistence) UpdateJobStatus(jobStatus *model.JobStatusModel) bool {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	matchedCount, ok := p.db.JobStatusRepository.UpdateOrInsertOne(ctx, jobStatus)
	return matchedCount != 0 && ok
}

func (p *Persistence) GetJobStatus(userId model.UserId) *model.JobStatusModel {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	jobStatus, _ := p.db.JobStatusRepository.FindByUserId(ctx, userId)
	return jobStatus
}

func (p *Persistence) DeleteUserByEmail(email model.UserEmail) bool {
	ctx, cancel := p.db.requestContext()
	defer cancel()
	userModel, ok := p.db.UsersRepository.FindByEmail(ctx, model.UserEmail(email))
	if !ok {
		return false
	}
	userId := model.UserId(userModel.Id.Hex())
	p.db.JobStatusRepository.DeleteByUserId(ctx, userId)
	deleted, ok := p.db.UsersRepository.DeleteOneById(ctx, userModel.Id)
	return deleted != 0 && ok
}
