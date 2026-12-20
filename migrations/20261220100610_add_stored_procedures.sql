-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE approve_place_suggestion(
    p_suggestion_id uuid,
    p_reviewer_id uuid
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_suggestion place_suggestions%ROWTYPE;
    v_place_id uuid;
BEGIN
    SELECT * INTO v_suggestion
    FROM place_suggestions
    WHERE id = p_suggestion_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'suggestion not found: %', p_suggestion_id
            USING ERRCODE = 'RPG01';
    END IF;

    IF v_suggestion.status <> 'pending' THEN
        RAISE EXCEPTION 'suggestion is not pending: %', p_suggestion_id
            USING ERRCODE = 'RPG02';
    END IF;

    INSERT INTO places(location_id, name, category, address, phone, website_url, latitude, longitude, description)
    VALUES (v_suggestion.location_id, v_suggestion.name, v_suggestion.category, v_suggestion.address,
            v_suggestion.phone, v_suggestion.website_url, v_suggestion.latitude, v_suggestion.longitude,
            v_suggestion.description)
    RETURNING id INTO v_place_id;

    UPDATE place_suggestions
    SET status = 'approved',
        reviewed_by = p_reviewer_id,
        reviewed_at = now(),
        place_id = v_place_id,
        rejection_reason = null
    WHERE id = p_suggestion_id;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE reject_place_suggestion(
    p_suggestion_id uuid,
    p_reviewer_id uuid,
    p_reason text
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_status text;
BEGIN
    SELECT status INTO v_status
    FROM place_suggestions
    WHERE id = p_suggestion_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'suggestion not found: %', p_suggestion_id
            USING ERRCODE = 'RPG01';
    END IF;

    IF v_status <> 'pending' THEN
        RAISE EXCEPTION 'suggestion is not pending: %', p_suggestion_id
            USING ERRCODE = 'RPG02';
    END IF;

    UPDATE place_suggestions
    SET status = 'rejected',
        reviewed_by = p_reviewer_id,
        reviewed_at = now(),
        rejection_reason = p_reason
    WHERE id = p_suggestion_id;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS approve_place_suggestion(uuid, uuid);
DROP PROCEDURE IF EXISTS reject_place_suggestion(uuid, uuid, text);
-- +goose StatementEnd
