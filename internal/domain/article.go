package domain

import "remarkablepro-common/domain/article"

// An article and its pieces are the shared module's, since every app that
// reads Wikipedia keeps them alike. Topic is one entry of a category's list.
type (
	Topic   = article.Topic
	Picture = article.Picture
	Part    = article.Part
	Article = article.Article
	Entry   = article.Entry
)
