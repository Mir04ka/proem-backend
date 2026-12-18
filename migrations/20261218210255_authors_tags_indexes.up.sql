CREATE INDEX IF NOT EXISTS idx_articles_author_public
    ON articles (author_id)
    WHERE is_published = TRUE AND visibility = 'public' AND moderation_status = 'approved';

CREATE INDEX IF NOT EXISTS idx_article_tags_tag_id
    ON article_tags (tag_id, article_id);