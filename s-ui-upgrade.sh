#!/usr/bin/env bash
set -Eeuo pipefail

unit=s-ui.service
version=1.3.10-custom.3
install_dir="${SUI_UPGRADE_INSTALL_DIR:-/usr/local/s-ui}"
installed="$install_dir/sui"
bundle="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
db_files=(s-ui.db s-ui.db-wal s-ui.db-shm s-ui.db-journal)

die() {
    printf 'Upgrade stopped: %s\n' "$*" >&2
    exit 1
}

service_control() {
    command systemctl "$@" 9>&-
}

[[ $EUID -eq 0 ]] || die "run this script with sudo or as root"
case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) die "this package supports only Linux amd64 and arm64" ;;
esac
[[ "$(uname -s)" == Linux ]] || die "this package requires Linux"
[[ "$install_dir" == /* && -f "$installed" && ! -L "$installed" ]] ||
    die "cannot find a regular installed binary at $installed"
[[ "$(service_control show --property=LoadState --value "$unit")" == loaded ]] ||
    die "cannot find the existing $unit service"
exec 9>"$install_dir/.upgrade.lock"
flock -n 9 || die "another s-ui upgrade is running"

binary_name="sui-linux-$arch"
binary="$bundle/$binary_name"
[[ -f "$binary" ]] || die "the archive is missing $binary_name"
(
    cd -- "$bundle"
    awk -v file="$binary_name" '$2 == file { print }' SHA256SUMS | sha256sum --check --strict -
) || die "the binary checksum does not match the package manifest"
reported_version="$("$binary" -v | awk '$1 == "S-UI" && $2 == "Panel" { print $3 }')"
[[ "$reported_version" == "$version" ]] ||
    die "the packaged binary does not report version $version"

was_active=0
pid="$(service_control show --property=MainPID --value "$unit")"
db_dir="$install_dir/db"
if [[ "$pid" =~ ^[1-9][0-9]*$ ]]; then
    was_active=1
    [[ "$(readlink -f -- "/proc/$pid/exe")" == "$(realpath -e -- "$installed")" ]] ||
        die "$unit is running a different executable"
    while IFS= read -r -d '' variable; do
        case "$variable" in
            SUI_DB_FOLDER=?*) db_dir="${variable#SUI_DB_FOLDER=}" ;;
        esac
    done < "/proc/$pid/environ"
    if [[ "$db_dir" != /* ]]; then
        db_dir="$(readlink -f -- "/proc/$pid/cwd")/$db_dir"
    fi
    if [[ -n "${SUI_UPGRADE_DB_DIR:-}" ]]; then
        [[ "$(realpath -e -- "$SUI_UPGRADE_DB_DIR")" == "$(realpath -e -- "$db_dir")" ]] ||
            die "SUI_UPGRADE_DB_DIR differs from the running service's database directory"
    fi
else
    exec_start="$(service_control show --property=ExecStart --value "$unit")"
    [[ "$exec_start" == *"path=$installed ;"* ]] || die "$unit uses a different executable"
    if [[ -n "${SUI_UPGRADE_DB_DIR:-}" ]]; then
        db_dir="$SUI_UPGRADE_DB_DIR"
    else
        declared_env="$(service_control show --property=Environment --value "$unit")"
        env_files="$(service_control show --property=EnvironmentFiles --value "$unit")"
        pass_env="$(service_control show --property=PassEnvironment --value "$unit")"
        [[ "$declared_env" != *SUI_DB_FOLDER=* && -z "$env_files" && "$pass_env" != *SUI_DB_FOLDER* ]] ||
            die "the stopped service has custom environment settings; set SUI_UPGRADE_DB_DIR to its database directory"
    fi
fi
db_dir="$(realpath -e -- "$db_dir")" || die "cannot resolve the existing database directory"
[[ -s "$db_dir/s-ui.db" && ! -L "$db_dir/s-ui.db" ]] ||
    die "cannot find a regular existing database at $db_dir/s-ui.db"

install -d -m 0700 -- "$install_dir/backups"
backup="$(mktemp -d "$install_dir/backups/before-custom.3-$(date +%Y%m%d-%H%M%S).XXXXXX")"
validation=
replacement=
stopping=0
swapped=0
complete=0

rollback() {
    local status=$?
    trap - EXIT
    set +e
    if [[ -n "$validation" ]]; then rm -rf -- "$validation"; fi
    if [[ -n "$replacement" ]]; then rm -f -- "$replacement"; fi
    if (( complete || ! stopping )); then exit "$status"; fi

    printf 'Upgrade failed. Backup: %s\n' "$backup" >&2
    local restored=1 file restore_candidate
    if (( swapped )); then
        if service_control stop "$unit"; then
            restore_candidate="$(mktemp "$install_dir/.sui-restore.XXXXXX")"
            if [[ -z "$restore_candidate" ]] ||
                ! cp -a -- "$backup/sui" "$restore_candidate" ||
                ! mv -fT -- "$restore_candidate" "$installed"; then
                restored=0
            fi
            for file in "${db_files[@]}"; do
                if [[ -f "$backup/database/$file" ]]; then
                    cp -ap -- "$backup/database/$file" "$db_dir/$file" || restored=0
                else
                    rm -f -- "$db_dir/$file" || restored=0
                fi
            done
        else
            restored=0
        fi
    fi
    if (( restored && was_active )); then
        service_control start "$unit" || restored=0
    fi
    if (( restored )); then
        printf 'The previous installation was retained or restored.\n' >&2
    else
        printf 'Automatic rollback could not finish. The backup remains at %s.\n' "$backup" >&2
    fi
    exit "$status"
}
trap rollback EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

stopping=1
service_control stop "$unit"
mkdir -- "$backup/database"
cp -a -- "$installed" "$backup/sui"
for file in "${db_files[@]}"; do
    if [[ -e "$db_dir/$file" ]]; then
        [[ -f "$db_dir/$file" && ! -L "$db_dir/$file" ]] ||
            die "unexpected database sidecar $db_dir/$file"
        cp -a -- "$db_dir/$file" "$backup/database/$file"
    fi
done
printf 'Database and executable backed up at %s\n' "$backup"

validation="$(mktemp -d "$backup/.validate.XXXXXX")"
cp -a -- "$backup/database/." "$validation/"
SUI_DB_FOLDER="$validation" "$binary" setting -show > "$backup/migration-check.log" 2>&1
grep -q '^Current panel settings:' "$backup/migration-check.log" ||
    die "the new binary could not open and migrate the database copy"

replacement="$(mktemp "$install_dir/.sui-upgrade.XXXXXX")"
cat -- "$binary" > "$replacement"
chown --reference="$installed" "$replacement"
chmod --reference="$installed" "$replacement"
swapped=1
mv -fT -- "$replacement" "$installed"

if (( was_active )); then
    service_control start "$unit"
    stable=0
    previous_pid=0
    for ((attempt=0; attempt<15; attempt++)); do
        pid="$(service_control show --property=MainPID --value "$unit")"
        if service_control is-active --quiet "$unit" && [[ "$pid" =~ ^[1-9][0-9]*$ ]]; then
            if [[ "$pid" == "$previous_pid" ]]; then
                stable=$((stable + 1))
            else
                stable=1
            fi
            previous_pid="$pid"
            if (( stable >= 3 )); then break; fi
        else
            stable=0
        fi
        sleep 1
    done
    (( stable >= 3 )) || die "$unit did not remain running after the upgrade"
fi

complete=1
printf 's-ui %s installed. Existing database: %s/s-ui.db\n' "$version" "$db_dir"
