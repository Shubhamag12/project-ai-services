package openshift

import (
	"context"
	"fmt"

	"github.com/project-ai-services/ai-services/internal/pkg/catalog/catalogns"
	clicommon "github.com/project-ai-services/ai-services/internal/pkg/catalog/cli/common"
	catalogConstants "github.com/project-ai-services/ai-services/internal/pkg/catalog/constants"
	catalogUtils "github.com/project-ai-services/ai-services/internal/pkg/catalog/utils"
	"github.com/project-ai-services/ai-services/internal/pkg/helm"
	openshiftruntime "github.com/project-ai-services/ai-services/internal/pkg/runtime/openshift"
	"github.com/project-ai-services/ai-services/internal/pkg/spinner"
)

func ResetCatalogPassword(ctx context.Context) error {
	catalog := catalogConstants.CatalogAppName
	namespace := catalogns.Get()

	// Create a new Helm client
	helmClient, err := helm.NewHelm(namespace)
	if err != nil {
		return fmt.Errorf("failed to create helm client: %w", err)
	}

	// Check if the catalog release exists
	if installed, err := clicommon.IsCatalogInstalled(ctx, helmClient, catalog, namespace); err != nil || !installed {
		return err
	}

	rt, err := openshiftruntime.NewOpenshiftClientWithNamespace(namespace)
	if err != nil {
		return fmt.Errorf("failed to create openshift client: %w", err)
	}

	// Collect new catalog password
	passwordHash, err := catalogUtils.PromptAndHashPassword()
	if err != nil {
		// Terminate reset password process if failed to collect password

		return err
	}

	passwordSecretData := map[string][]byte{
		"admin-password": []byte(passwordHash),
	}

	s := spinner.New("Reset catalog admin password...")
	s.Start(ctx)

	// The catalog mounts the secret as a volume and re-reads it, so no restart is needed.
	if err := rt.MergeSecretData(ctx, catalogConstants.CatalogSecretName, passwordSecretData); err != nil {
		s.Fail("Password reset failed.")

		return fmt.Errorf("failed to reset catalog password: %w", err)
	}

	s.Stop("Password reset completed.")

	return nil
}
