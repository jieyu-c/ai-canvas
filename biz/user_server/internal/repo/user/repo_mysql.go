package user

import (
	"context"
	"database/sql"
	"errors"

	biz_user "github.com/jieyu-c/ai-canvas/biz/user_server/internal/biz/user"
	"github.com/jieyu-c/ai-canvas/biz/user_server/internal/repo/model/user"
)

var _ Repo = (*RepoImpl)(nil)

type RepoImpl struct {
	userModel user.UserModel
}

func NewRepo(userModel user.UserModel) *RepoImpl {
	return &RepoImpl{userModel: userModel}
}

func (repo *RepoImpl) FindById(ctx context.Context, userId int64) (*biz_user.User, error) {
	modelUser, err := repo.userModel.FindOne(ctx, userId)
	switch {
	case errors.Is(err, user.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return toDomain(modelUser), nil
	}
}

func (repo *RepoImpl) FindByPhone(ctx context.Context, phone string) (*biz_user.User, error) {
	entity, err := repo.userModel.FindOneByPhone(ctx, sql.NullString{String: phone, Valid: true})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return toDomain(entity), nil
	}

}

func (repo *RepoImpl) Save(ctx context.Context, user *biz_user.User) (*biz_user.User, error) {
	modelUser := toModel(user)
	var res sql.Result
	var err error
	if modelUser.Id > 0 {
		// 用户已经存在
		err = repo.userModel.Update(ctx, modelUser)
	} else {
		res, err = repo.userModel.Insert(ctx, modelUser)
	}
	if err != nil {
		return nil, err
	}
	if res != nil {
		lastInsertId, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		modelUser.Id = lastInsertId
	}
	return toDomain(modelUser), nil
}

func toDomain(entity *user.User) *biz_user.User {
	return &biz_user.User{
		Id:         entity.Id,
		Username:   entity.Username,
		Password:   entity.Password,
		CreateTime: entity.CreateTime,
		UpdateTime: entity.UpdateTime,
		Phone:      entity.Phone.String,
		Status:     entity.Status,
	}
}

func toModel(entity *biz_user.User) *user.User {
	return &user.User{
		Id:         entity.Id,
		Username:   entity.Username,
		Password:   entity.Password,
		CreateTime: entity.CreateTime,
		UpdateTime: entity.UpdateTime,
		Phone:      sql.NullString{String: entity.Phone, Valid: true},
		Status:     entity.Status,
	}
}
