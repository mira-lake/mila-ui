package terrain

import (
	"github.com/egoist/mygo/ui"
	terraincore "github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
)

// ActivityTerrainOptions aliases the public terrain type.
type ActivityTerrainOptions = terraincore.ActivityTerrainOptions

// ActivityTerrain delegates to the terrain component implementation.
func ActivityTerrain(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions) ui.Element {
	return terraincore.ActivityTerrain(c, s, o)
}

// TerrainHour aliases the public terrain type.
type TerrainHour = terraincore.TerrainHour

// TerrainSummary aliases the public terrain type.
type TerrainSummary = terraincore.TerrainSummary

// ActivityTerrainState aliases the public terrain type.
type ActivityTerrainState = terraincore.ActivityTerrainState
