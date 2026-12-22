-- 0106: Grimmory counts its own rating out of 10, always (ADR-0966). The owner confirmed it ("grimmory stars are confirmed to
-- be 10. Why do we still have an option for that?"), so the choice of 5 or 10, and the state of not having said, are gone.
-- A connection made before this had a scale of 0 (not said) or whatever the reader chose; every one now counts out of 10.
UPDATE grimmory_connections SET rating_scale = 10 WHERE rating_scale <> 10;
