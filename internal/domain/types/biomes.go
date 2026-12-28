package types

type Biome string

const (
	BiomeUnknown   Biome = "biome.unknown"
	BiomeOcean     Biome = "biome.ocean"
	BiomeLake      Biome = "biome.lake"
	BiomeMountain  Biome = "biome.mountain"
	BiomeTundra    Biome = "biome.tundra"
	BiomeDesert    Biome = "biome.desert"
	BiomeForest    Biome = "biome.forest"
	BiomeSwamp     Biome = "biome.swamp"
	BiomeGrassland Biome = "biome.grassland"
	BiomeJungle    Biome = "biome.jungle"
	BiomeTaiga     Biome = "biome.taiga"
	BiomeSavanna   Biome = "biome.savanna"
	BiomeGlacier   Biome = "biome.glacier"
	BiomeCoast     Biome = "biome.coast"
)

var (
	BiomesWater = []Biome{
		BiomeOcean,
		BiomeLake,
	}
	BiomesLand = []Biome{
		BiomeMountain,
		BiomeTundra,
		BiomeDesert,
		BiomeForest,
		BiomeSwamp,
		BiomeGrassland,
		BiomeJungle,
		BiomeTaiga,
		BiomeSavanna,
		BiomeGlacier,
		BiomeCoast,
	}
)
