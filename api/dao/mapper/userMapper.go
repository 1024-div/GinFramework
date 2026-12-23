package mapper

import (
	"gin_framework/api/dao/model"
	"gin_framework/config"

	"github.com/jmoiron/sqlx"
)

type IUserMapper interface {
	UserLogin(string) (*model.QueryUserLogin, error)
}

type UserMapper struct {
	sqlClient *sqlx.DB
}

func NewUserMapper() IUserMapper {
	return &UserMapper{
		sqlClient: config.MysqlClient,
	}
}

func (um *UserMapper) UserLogin(userName string) (*model.QueryUserLogin, error) {
	query := "select id, username, nickname, email, phone, password_hash, avatar, status from users where username=?"
	queryUserLogin := new(model.QueryUserLogin)
	err := um.sqlClient.Get(queryUserLogin, query, userName)
	if err != nil {
		return nil, err
	}
	return queryUserLogin, nil
}
