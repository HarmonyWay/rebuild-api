-- A fresh id for every claim. Complete, Fail and Requeue must name it, so a
-- worker whose claim was taken away by stale recovery cannot change the plan
-- once another worker has claimed it.
ALTER TABLE plans ADD COLUMN lease_id UUID;
