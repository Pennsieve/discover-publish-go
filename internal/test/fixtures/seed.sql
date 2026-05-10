SET search_path TO "1";

-- Dataset assets first so we can FK into them from datasets.
INSERT INTO dataset_assets (id, name, s3_bucket, s3_key, dataset_id) VALUES
  ('11111111-1111-1111-1111-111111111111', 'banner.png',    'asset-src-bucket', '1/100/aaa/banner.png',    100),
  ('22222222-2222-2222-2222-222222222222', 'readme.md',     'asset-src-bucket', '1/100/bbb/readme.md',     100);
-- changelog deliberately omitted: forces the GetOrCreateChangelog code path.

INSERT INTO datasets (id, name, state, description, license, tags, node_id, banner_id, readme_id) VALUES
  (100, 'Test Dataset', 'READY', 'A small fixture dataset for integration tests',
        'MIT',
        ARRAY['neural','test']::VARCHAR(255)[],
        'N:dataset:100',
        '11111111-1111-1111-1111-111111111111',
        '22222222-2222-2222-2222-222222222222');

-- Top-level package "ScanFolder" (a Collection / folder, no source files).
INSERT INTO packages (id, name, type, state, dataset_id, parent_id, node_id) VALUES
  (200, 'ScanFolder', 'Collection', 'READY', 100, NULL, 'N:package:200');

-- A single-file package nested under ScanFolder; will flatten into
-- ScanFolder/ScanA.png (single source).
INSERT INTO packages (id, name, type, state, dataset_id, parent_id, node_id) VALUES
  (201, 'ScanA', 'Image', 'READY', 100, 200, 'N:package:201');

-- A multi-file package at the dataset root.
INSERT INTO packages (id, name, type, state, dataset_id, parent_id, node_id) VALUES
  (202, 'BulkData', 'Image', 'READY', 100, NULL, 'N:package:202');

-- A package whose source file's basename matches an ignore-list entry; the
-- file should be filtered out and produce no copy action.
INSERT INTO packages (id, name, type, state, dataset_id, parent_id, node_id) VALUES
  (203, 'IgnoreMe', 'Image', 'READY', 100, NULL, 'N:package:203');

-- Source files. Bucket/key reference the integration test's source bucket.
INSERT INTO files (id, package_id, name, file_type, s3_bucket, s3_key, object_type, size, uuid, uploaded_state) VALUES
  (1000, 201, 'scan_a',            'PNG',  'src-bucket', 'pkg/201/scan_a.png',  'Source', 11, '00000000-0000-0000-0000-000000000001', 'UPLOADED'),
  (1001, 202, 'bulk1',             'PNG',  'src-bucket', 'pkg/202/bulk1.png',   'Source', 22, '00000000-0000-0000-0000-000000000002', 'UPLOADED'),
  (1002, 202, 'bulk2',             'PNG',  'src-bucket', 'pkg/202/bulk2.png',   'Source', 33, '00000000-0000-0000-0000-000000000003', 'UPLOADED'),
  (1003, 203, 'ignored',           'PNG',  'src-bucket', 'pkg/203/ignored.png', 'Source', 44, '00000000-0000-0000-0000-000000000004', 'UPLOADED'),
  -- A source file that should be filtered by excludePending (uploaded_state='PENDING').
  (1004, 202, 'pending_bulk',      'PNG',  'src-bucket', 'pkg/202/pending.png', 'Source', 55, '00000000-0000-0000-0000-000000000005', 'PENDING');

-- The ignore-list filter is applied to the post-flatten file-key basename.
-- For the single-source `IgnoreMe` package, that's "IgnoreMe.png" (the
-- package name + the source's extension), not the source's "ignored.png".
INSERT INTO dataset_ignore_files (dataset_id, file_name) VALUES
  (100, 'IgnoreMe.png');
