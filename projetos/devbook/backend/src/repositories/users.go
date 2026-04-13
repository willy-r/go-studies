package repositories

import (
	"backend/src/models"
	"database/sql"
	"fmt"
)

type UsersRepository struct {
	db *sql.DB
}

func NewUsersRepository(db *sql.DB) *UsersRepository {
	return &UsersRepository{db}
}

func (repository UsersRepository) Create(u models.User) (uint64, error) {
	smt, err := repository.db.Prepare(
		"insert into users (name, nick, email, hashed_password) values (?, ?, ?, ?)",
	)
	if err != nil {
		return 0, err
	}
	defer smt.Close()

	result, err := smt.Exec(u.Name, u.Nick, u.Email, u.Password)
	if err != nil {
		return 0, err
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(insertedId), nil
}

func (repository UsersRepository) Search(nameOrNick string) ([]models.User, error) {
	nameOrNick = fmt.Sprintf("%%%s%%", nameOrNick)

	rows, err := repository.db.Query(
		"select id, name, nick, email, created_at from users where name like ? or nick like ?",
		nameOrNick, nameOrNick,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err = rows.Scan(
			&u.Id,
			&u.Name,
			&u.Nick,
			&u.Email,
			&u.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}

func (repository *UsersRepository) SearchById(userId uint64) (models.User, error) {
	rows, err := repository.db.Query(
		"select id, name, nick, email, created_at from users where id = ?",
		userId,
	)
	if err != nil {
		return models.User{}, err
	}
	defer rows.Close()

	var u models.User
	if rows.Next() {
		if err = rows.Scan(
			&u.Id,
			&u.Name,
			&u.Nick,
			&u.Email,
			&u.CreatedAt,
		); err != nil {
			return models.User{}, err
		}
	}

	return u, nil
}

func (repository *UsersRepository) Update(userId uint64, u models.User) error {
	smt, err := repository.db.Prepare(
		"update users set name = ?, nick = ?, email = ? where id = ?",
	)
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(u.Name, u.Nick, u.Email, userId); err != nil {
		return err
	}

	return nil
}

func (repository *UsersRepository) Delete(userId uint64) error {
	smt, err := repository.db.Prepare("delete from users where id = ?")
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(userId); err != nil {
		return err
	}

	return nil
}

func (repository *UsersRepository) SearchByEmail(email string) (models.User, error) {
	rows, err := repository.db.Query(
		"select id, hashed_password from users where email = ?",
		email,
	)
	if err != nil {
		return models.User{}, err
	}
	defer rows.Close()

	var u models.User
	if rows.Next() {
		if err = rows.Scan(&u.Id, &u.Password); err != nil {
			return models.User{}, err
		}
	}

	return u, nil
}

func (repository *UsersRepository) Follow(userId uint64, followerId uint64) error {
	// ignore will ignore user that already follows the same user
	smt, err := repository.db.Prepare(
		"insert ignore into followers (user_id, follower_id) values (?, ?)",
	)
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(userId, followerId); err != nil {
		return err
	}

	return nil
}

func (repository *UsersRepository) Unfollow(userId uint64, followerId uint64) error {
	smt, err := repository.db.Prepare(
		"delete from followers where user_id = ? and follower_id = ?",
	)
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(userId, followerId); err != nil {
		return err
	}

	return nil
}

func (repository *UsersRepository) SearchFollowers(userId uint64) ([]models.User, error) {
	rows, err := repository.db.Query(`
		select u.id, u.name, u.nick, u.email, u.created_at from users u
		inner join followers f on u.id = f.follower_id
		where f.user_id = ?
	`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err = rows.Scan(
			&u.Id,
			&u.Name,
			&u.Nick,
			&u.Email,
			&u.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}

func (repository *UsersRepository) SearchFollowing(userId uint64) ([]models.User, error) {
	rows, err := repository.db.Query(`
		select u.id, u.name, u.nick, u.email, u.created_at from users u
		inner join followers f on u.id = f.user_id
		where f.follower_id = ?
	`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err = rows.Scan(
			&u.Id,
			&u.Name,
			&u.Nick,
			&u.Email,
			&u.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}

func (repository *UsersRepository) SearchUserHashedPassword(userId uint64) (string, error) {
	rows, err := repository.db.Query(
		"select hashed_password from users where id = ?",
		userId,
	)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var u models.User
	if rows.Next() {
		if err = rows.Scan(&u.Password); err != nil {
			return "", err
		}
	}

	return u.Password, nil
}

func (repository *UsersRepository) UpdatePassword(userId uint64, newHashedPassword string) error {
	smt, err := repository.db.Prepare(
		"update users set hashed_password = ? where id = ?",
	)
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(newHashedPassword, userId); err != nil {
		return err
	}

	return nil
}
