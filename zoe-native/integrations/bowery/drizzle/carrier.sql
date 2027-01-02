CREATE TABLE carrier (
 slot INTEGER PRIMARY KEY AUTOINCREMENT,
 id TEXT NOT NULL UNIQUE,
 kind TEXT NOT NULL CHECK(kind IN ('person','request','connection','message')),
 owner TEXT NOT NULL,
 recipient TEXT NOT NULL DEFAULT '',
 visibility TEXT NOT NULL DEFAULT 'private' CHECK(visibility IN ('private','directory')),
 state TEXT NOT NULL DEFAULT 'open',
 body TEXT NOT NULL CHECK(json_valid(body)),
 created_at TEXT NOT NULL,
 updated_at TEXT NOT NULL
);
--> statement-breakpoint
CREATE INDEX carrier_owner ON carrier(owner,slot);
--> statement-breakpoint
CREATE INDEX carrier_recipient ON carrier(recipient,slot);
--> statement-breakpoint
CREATE INDEX carrier_visible ON carrier(kind,visibility,slot);
--> statement-breakpoint
CREATE UNIQUE INDEX carrier_person_owner ON carrier(owner) WHERE kind='person';
--> statement-breakpoint
CREATE UNIQUE INDEX carrier_connection_pair ON carrier(owner,recipient) WHERE kind='connection';
--> statement-breakpoint
CREATE UNIQUE INDEX carrier_connection_unordered_pair ON carrier(
 CASE WHEN owner<recipient THEN owner ELSE recipient END,
 CASE WHEN owner<recipient THEN recipient ELSE owner END
) WHERE kind='connection';
