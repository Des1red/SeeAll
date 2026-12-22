package model

const (
	AudienceAll     = "all"
	AudienceDaily   = "daily"
	AudienceGeneral = "general"
	AudienceGreece  = "greece"
	AudienceTech    = "tech"
	AudienceSports  = "sports"
	AudienceFinance = "finance"
)

type audienceCategory struct {
	name          string
	includedInAll bool
}

var audienceCategories = [...]audienceCategory{
	{
		name: AudienceAll,
	},
	{
		name:          AudienceDaily,
		includedInAll: true,
	},
	{
		name: AudienceGeneral,
	},
	{
		name:          AudienceGreece,
		includedInAll: true,
	},
	{
		name:          AudienceTech,
		includedInAll: true,
	},
	{
		name:          AudienceSports,
		includedInAll: true,
	},
	{
		name:          AudienceFinance,
		includedInAll: true,
	},
}

const AudienceCategoryCount = len(audienceCategories)

func AudienceCategories() []string {

	categories := make(
		[]string,
		0,
		AudienceCategoryCount,
	)

	for _, category := range audienceCategories {
		categories = append(
			categories,
			category.name,
		)
	}

	return categories
}

func AllNewsCategories() []string {

	categories := make(
		[]string,
		0,
		AudienceCategoryCount,
	)

	for _, category := range audienceCategories {

		if !category.includedInAll {
			continue
		}

		categories = append(
			categories,
			category.name,
		)
	}

	return categories
}

func ValidAudienceCategory(name string) bool {

	for _, category := range audienceCategories {

		if category.name == name {
			return true
		}
	}

	return false
}

func AudienceIncludedInAll(name string) bool {

	for _, category := range audienceCategories {

		if category.name == name {
			return category.includedInAll
		}
	}

	return false
}
