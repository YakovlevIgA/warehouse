
CREATE TABLE items (
                       id SERIAL PRIMARY KEY,
                       name TEXT NOT NULL CHECK (length(name) > 0),
                       description TEXT,
                       quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),
                       created_at TIMESTAMP DEFAULT now(),
                       updated_at TIMESTAMP DEFAULT now(),
                       created_by INT
);


CREATE TABLE items_history (
                               id SERIAL PRIMARY KEY,
                               item_id INT NOT NULL,
                               action TEXT NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    old_name TEXT,
    old_description TEXT,
    old_quantity INT,
    new_name TEXT,
    new_description TEXT,
    new_quantity INT,
    changed_at TIMESTAMP DEFAULT now(),
    changed_by INT,
    created_by INT
);


CREATE OR REPLACE FUNCTION log_item_change() RETURNS TRIGGER AS $$
BEGIN

    IF TG_OP = 'INSERT' THEN
        INSERT INTO items_history(
            item_id, action, new_name, new_description, new_quantity,
            changed_at, changed_by, created_by
        ) VALUES (
            NEW.id, 'INSERT', NEW.name, NEW.description, NEW.quantity,
            now(),
            NULLIF(current_setting('app.current_user_id', true), '')::INT,
            NEW.created_by
        );
RETURN NEW;


ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO items_history(
            item_id, action,
            old_name, old_description, old_quantity,
            new_name, new_description, new_quantity,
            changed_at, changed_by, created_by
        ) VALUES (
            OLD.id, 'UPDATE',
            OLD.name, OLD.description, OLD.quantity,
            NEW.name, NEW.description, NEW.quantity,
            now(),
            NULLIF(current_setting('app.current_user_id', true), '')::INT,
            OLD.created_by
        );
RETURN NEW;


ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO items_history(
            item_id, action,
            old_name, old_description, old_quantity,
            changed_at, changed_by, created_by
        ) VALUES (
            OLD.id, 'DELETE',
            OLD.name, OLD.description, OLD.quantity,
            now(),
            NULLIF(current_setting('app.current_user_id', true), '')::INT,
            OLD.created_by
        );
RETURN OLD;
END IF;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER items_change_trigger
    AFTER INSERT OR UPDATE OR DELETE ON items
    FOR EACH ROW
    EXECUTE FUNCTION log_item_change();
