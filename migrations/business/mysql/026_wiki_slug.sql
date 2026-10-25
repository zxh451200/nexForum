-- Wiki slug 在租户内唯一。
CREATE UNIQUE INDEX uk_wiki_slug ON wiki (tenant_id, slug);
