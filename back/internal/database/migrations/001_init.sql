create table `files` (
  `fileId` varchar(38) not null,
  `Name` varchar(255) not null default "file",
  `ExpiresAt` DATETIME not null,
  primary key (`fileId`)
)