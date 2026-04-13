package repositories

import (
	"backend/src/models"
	"database/sql"
)

type PostsRepository struct {
	db *sql.DB
}

func NewPostsRepository(db *sql.DB) *PostsRepository {
	return &PostsRepository{db}
}

func (repository PostsRepository) Create(post models.Post) (uint64, error) {
	smt, err := repository.db.Prepare(
		"insert into posts (title, content, author_id) values (?, ?, ?)",
	)
	if err != nil {
		return 0, err
	}
	defer smt.Close()

	result, err := smt.Exec(post.Title, post.Content, post.AuthorId)
	if err != nil {
		return 0, err
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(insertedId), nil
}

func (repository *PostsRepository) SearchById(postId uint64) (models.Post, error) {
	rows, err := repository.db.Query(`
		select p.*, u.nick from posts p
		inner join users u on u.id = p.author_id
		where p.id = ?
	`, postId)
	if err != nil {
		return models.Post{}, err
	}
	defer rows.Close()

	var post models.Post
	if rows.Next() {
		if err = rows.Scan(
			&post.Id,
			&post.Title,
			&post.Content,
			&post.Likes,
			&post.CreatedAt,
			&post.AuthorId,
			&post.AuthorNick,
		); err != nil {
			return models.Post{}, err
		}
	}

	return post, nil
}

func (repository *PostsRepository) Search(userId uint64) ([]models.Post, error) {
	rows, err := repository.db.Query(`
		select distinct p.*, u.nick from posts p
		inner join users u on u.id = p.author_id
		inner join followers f on p.author_id = f.user_id
		where u.id = ? or f.follower_id = ?
		order by 1 desc
	`, userId, userId)
	if err != nil {
		return nil, err
	}

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err = rows.Scan(
			&post.Id,
			&post.Title,
			&post.Content,
			&post.Likes,
			&post.CreatedAt,
			&post.AuthorId,
			&post.AuthorNick,
		); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (repository *PostsRepository) Update(postId uint64, post models.Post) error {
	smt, err := repository.db.Prepare("update posts set title = ?, content = ? where id = ?")
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(post.Title, post.Content, postId); err != nil {
		return err
	}

	return nil
}

func (repository *PostsRepository) Delete(postId uint64) error {
	smt, err := repository.db.Prepare("delete from posts where id = ?")
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(postId); err != nil {
		return err
	}

	return nil
}

func (repository *PostsRepository) SearchByUserId(userId uint64) ([]models.Post, error) {
	rows, err := repository.db.Query(`
		select p.*, u.nick from posts p
		inner join users u on u.id = p.author_id
		where p.author_id = ?
		order by 1 desc
	`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err = rows.Scan(
			&post.Id,
			&post.Title,
			&post.Content,
			&post.Likes,
			&post.CreatedAt,
			&post.AuthorId,
			&post.AuthorNick,
		); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (repository *PostsRepository) Like(postId uint64) error {
	smt, err := repository.db.Prepare("update posts set likes = likes + 1 where id = ?")
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(postId); err != nil {
		return err
	}

	return nil
}

func (repository *PostsRepository) Dislike(postId uint64) error {
	smt, err := repository.db.Prepare(`
		update posts set likes =
		case when likes > 0 then likes - 1 else 0 end
		where id = ?
	`)
	if err != nil {
		return err
	}
	defer smt.Close()

	if _, err = smt.Exec(postId); err != nil {
		return err
	}

	return nil
}
