- improved counters
    - duplicates counters when linked videos
    - discarded partner's files not counted 
    - correct counters when the same path/file is found in different parts of the the archive
- improved logs
    - the zip file that contains the asset file is now logged
- honor `inLockedFolder: true` from Google Photos supplemental metadata:
  matching assets are uploaded directly into Immich's locked folder with
  `visibility=locked` and never appear on the timeline. Description, GPS
  and rating from the Google JSON are dropped because Immich's
  `/auth/session/unlock` endpoint rejects API-key auth (spec says it should
  work, server disagrees — upstream bug), so metadata PATCH cannot succeed
  on already-locked assets. Capture date is preserved via the upload form.
  Requires Immich >= 1.128.0; older servers keep the assets on the timeline
  and emit a single warning.
