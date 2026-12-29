create table `files` (
  `fileId` varchar(38) not null,
  `name` varchar(255) not null default "file",
  `expiresAt` DATETIME not null,
  primary key (`fileId`)
)