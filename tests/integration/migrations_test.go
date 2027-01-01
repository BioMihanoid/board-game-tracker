//go:build integration

package integration

import (
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/repository/postgres/migrations"
)

func TestGamesMigration_CreatesCatalog(t *testing.T) {
	// Arrange
	ctx := t.Context()
	db := openDB(t)
	provider, err := migrations.New(db)
	require.NoError(t, err)

	// Act
	_, err = provider.UpTo(ctx, 1)

	// Assert
	require.NoError(t, err)
	version, err := provider.GetDBVersion(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, version)
	_, err = db.ExecContext(ctx, `INSERT INTO games (id,name,genres) VALUES ('a','Game',ARRAY['strategy'])`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO games (id,name,type,base_game_id) VALUES
 ('b','Box','Дополнение','a'),('c','Card','Промо','a')`)
	require.NoError(t, err)
}

func TestGamesMigration_RejectsInvalidData(t *testing.T) {
	// Arrange
	ctx := t.Context()
	db := openDB(t)
	provider, err := migrations.New(db)
	require.NoError(t, err)
	_, err = provider.UpTo(ctx, 1)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO games (id,name) VALUES ('a','Game');
 INSERT INTO games (id,name,type,base_game_id) VALUES ('b','Box','Дополнение','a')`)
	require.NoError(t, err)

	for _, tc := range []struct{ name, query, code string }{
		{"BlankName", "INSERT INTO games (name) VALUES ('  ')", "23514"},
		{"MissingBaseGame", "INSERT INTO games (name,type) VALUES ('Extra','Дополнение')", "23514"},
		{"BaseGameWithParent", "INSERT INTO games (name,base_game_id) VALUES ('Base','a')", "23514"},
		{"PromoOfExpansion", "INSERT INTO games (name,type,base_game_id) VALUES ('Extra','Промо','b')", "23503"},
		{"DeleteReferencedGame", "DELETE FROM games WHERE id='a'", "23503"},
		{"InvertedPlayerRange", "UPDATE games SET min_players=4,max_players=2", "23514"},
		{"InvertedDurationRange", "UPDATE games SET min_playtime_minutes=60,max_playtime_minutes=15", "23514"},
		{"NegativeCost", "UPDATE games SET cost=-1", "23514"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			_, err := db.ExecContext(ctx, tc.query)

			// Assert
			var pg *pq.Error
			require.ErrorAs(t, err, &pg, tc.query)
			require.Equal(t, tc.code, pg.SQLState(), tc.query)
		})
	}
}

func TestGamesMigration_RollbackRemovesTable(t *testing.T) {
	// Arrange
	ctx := t.Context()
	db := openDB(t)
	provider, err := migrations.New(db)
	require.NoError(t, err)
	_, err = provider.UpTo(ctx, 1)
	require.NoError(t, err)

	// Act
	_, err = provider.Down(ctx)

	// Assert
	require.NoError(t, err)
	var gone bool
	require.NoError(t, db.QueryRowContext(ctx, "SELECT to_regclass('games') IS NULL").Scan(&gone))
	require.True(t, gone)
	version, err := provider.GetDBVersion(ctx)
	require.NoError(t, err)
	require.Zero(t, version)
}

func TestMigrations_RepeatedUpSkipsAppliedVersions(t *testing.T) {
	// Arrange
	ctx := t.Context()
	provider, err := migrations.New(openDB(t))
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)

	// Act
	again, err := provider.Up(ctx)

	// Assert
	require.NoError(t, err)
	require.Empty(t, again)
}
