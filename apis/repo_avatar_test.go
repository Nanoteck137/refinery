package apis

import (
	"testing"

	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/forgejo"
)

func TestConvertForgejoRepositoryAvatarIsNullWhenEmpty(t *testing.T) {
	empty := ConvertForgejoRepository(forgejo.Repository{})
	if empty.AvatarUrl != nil {
		t.Fatalf("avatarUrl = %q, want nil", *empty.AvatarUrl)
	}

	avatar := "https://forgejo.example/repo-avatars/abc"
	withAvatar := ConvertForgejoRepository(forgejo.Repository{
		AvatarURL: avatar,
	})
	if withAvatar.AvatarUrl == nil || *withAvatar.AvatarUrl != avatar {
		t.Fatalf("avatarUrl = %v, want %q", withAvatar.AvatarUrl, avatar)
	}
}

func TestConvertDBProjectAvatarIsNullWhenEmpty(t *testing.T) {
	empty := ConvertDBProject(database.Project{})
	if empty.AvatarUrl != nil {
		t.Fatalf("avatarUrl = %q, want nil", *empty.AvatarUrl)
	}

	avatar := "https://forgejo.example/repo-avatars/abc"
	withAvatar := ConvertDBProject(database.Project{AvatarUrl: avatar})
	if withAvatar.AvatarUrl == nil || *withAvatar.AvatarUrl != avatar {
		t.Fatalf("avatarUrl = %v, want %q", withAvatar.AvatarUrl, avatar)
	}
}
