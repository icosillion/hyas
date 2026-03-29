table(
    name = "audit_logs",
    schema = schema.public,
    columns = [
        column(
            name = "id",
            nullable = False,
            default = sql("uuid_generate_v7()"),
            type = uuid,
        ),
        column(
            name = "organisation_id",
            nullable = True,
            type = uuid,
        ),
        column(
            name = "actor",
            nullable = False,
            type = varchar(255),
        ),
        column(
            name = "action",
            nullable = False,
            type = varchar(255),
        ),
        column(
            name = "resource",
            nullable = True,
            default = sql("NULL::character varying"),
            type = varchar(1024),
        ),
        column(
            name = "action_time",
            nullable = False,
            type = timestamp,
        ),
    ],
    primary_key = primary_key(
        columns = [
            column.id,
        ],
    ),
    foreign_keys = [
        foreign_key(
            name = "fk_d62f28589e6b1585",
            columns = [column.organisation_id],
            ref_columns = [table.organisations.column.id],
            on_update = NO_ACTION,
            on_delete = NO_ACTION,
        ),
    ],
    indices = [
        index(
            name = "idx_d62f28589e6b1585",
            columns = ["organisation_id"],
        ),
    ],
)
