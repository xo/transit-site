CREATE FUNCTION touch() RETURNS trigger AS $$
BEGIN
  NEW.updated := now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION slug(title text) RETURNS text AS $$
  import re
  return re.sub(r"[^a-z0-9]+", "-", title.lower()).strip("-")
$$ LANGUAGE plpython3u;

DO $$ BEGIN RAISE NOTICE 'ready'; END $$;
