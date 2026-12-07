#!/bin/bash

red='\033[0;31m'
green='\033[0;32m'
yellow='\033[0;33m'
plain='\033[0m'

cur_dir=$(pwd)

# check root
[[ $EUID -ne 0 ]] && echo -e "${red}Fatal error:${plain} Please run this script with root privilege" && exit 1

# Check OS and set release variable
if [[ -f /etc/os-release ]]; then
    source /etc/os-release
    release=$ID
elif [[ -f /usr/lib/os-release ]]; then
    source /usr/lib/os-release
    release=$ID
else
    echo "Failed to check the system OS, please contact the author!" >&2
    exit 1
fi
echo "The OS release is: $release"

arch() {
    case "$(uname -m)" in
    x86_64 | x64 | amd64) echo 'amd64' ;;
    i*86 | x86) echo '386' ;;
    armv8* | armv8 | arm64 | aarch64) echo 'arm64' ;;
    armv7* | armv7 | arm) echo 'armv7' ;;
    armv6* | armv6) echo 'armv6' ;;
    armv5* | armv5) echo 'armv5' ;;
    s390x) echo 's390x' ;;
    *) echo -e "${red}Unsupported CPU architecture!${plain}" && exit 1 ;;
    esac
}

ARCH_NAME=$(arch)
echo "arch: ${ARCH_NAME}"

# Parse options (CLI args override env vars)
LOCAL_TAR="${LOCAL_TAR:-}"
CUSTOM_URL="${SUI_DOWNLOAD_URL:-}"
DEFAULT_REPO="zephyr7zhang/s-ui-custom"
CUSTOM_REPO="${SUI_REPO:-${DEFAULT_REPO}}"
TARGET_VERSION="${VERSION:-}"
NON_INTERACTIVE="${NON_INTERACTIVE:-0}"

show_help() {
    cat <<EOF
Usage: bash s-ui-install.sh [OPTIONS] [VERSION | DOWNLOAD_URL | LOCAL_TAR_PATH]

Options:
  -f, --file <path>       Install/upgrade from a local s-ui-linux-*.tar.gz package
  -u, --url <url>         Download package from a custom direct URL (GitHub Release/mirror/etc.)
  -r, --repo <owner/repo> GitHub repo to fetch releases from (default: ${DEFAULT_REPO})
  -v, --version <tag>     Release tag/version to install (e.g. v1.3.10)
  -y, --yes               Non-interactive mode (keep existing DB/settings, auto-init random creds if fresh)
  -h, --help              Show this help message

Examples:
  # 1. Local offline package in current directory (auto-detected if s-ui-linux-\$(arch).tar.gz exists)
  bash s-ui-install.sh --file ./s-ui-linux-amd64.tar.gz

  # 2. Custom release / mirror URL
  bash s-ui-install.sh --url https://example.com/s-ui-linux-amd64.tar.gz

  # 3. Custom GitHub repository release
  bash s-ui-install.sh --repo myuser/my-s-ui --version v1.3.10-custom
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
    -f | --file)
        LOCAL_TAR="$2"
        shift 2
        ;;
    -u | --url)
        CUSTOM_URL="$2"
        shift 2
        ;;
    -r | --repo)
        CUSTOM_REPO="$2"
        shift 2
        ;;
    -v | --version)
        TARGET_VERSION="$2"
        shift 2
        ;;
    -y | --yes)
        NON_INTERACTIVE=1
        shift
        ;;
    -h | --help)
        show_help
        exit 0
        ;;
    http://* | https://*)
        CUSTOM_URL="$1"
        shift
        ;;
    *.tar.gz | *.tgz)
        LOCAL_TAR="$1"
        shift
        ;;
    *)
        if [[ -f "$1" ]]; then
            LOCAL_TAR="$1"
        else
            TARGET_VERSION="$1"
        fi
        shift
        ;;
    esac
done

install_base() {
    # Skip apt/yum update when installing purely offline and tar+systemctl already exist
    if [[ -n "${LOCAL_TAR}" ]] && command -v tar >/dev/null 2>&1; then
        return 0
    fi
    case "${release}" in
    centos | almalinux | rocky | oracle)
        yum install -y -q wget curl tar tzdata
        ;;
    fedora)
        dnf install -y -q wget curl tar tzdata
        ;;
    arch | manjaro | parch)
        pacman -Sy --noconfirm wget curl tar tzdata
        ;;
    opensuse-tumbleweed)
        zypper -q install -y wget curl tar timezone
        ;;
    *)
        apt-get update && apt-get install -y -q wget curl tar tzdata
        ;;
    esac
}

config_after_install() {
    echo -e "${yellow}Migration...${plain}"
    /usr/local/s-ui/sui migrate

    if [[ "${NON_INTERACTIVE}" == "1" ]]; then
        config_confirm="n"
    else
        echo -e "${yellow}Install/update finished! For security it's recommended to modify panel settings${plain}"
        read -p "Do you want to continue with the modification [y/n]? " config_confirm
    fi

    if [[ "${config_confirm}" == "y" || "${config_confirm}" == "Y" ]]; then
        echo -e "Enter the ${yellow}panel port${plain} (leave blank for existing/default value):"
        read config_port
        echo -e "Enter the ${yellow}panel path${plain} (leave blank for existing/default value):"
        read config_path

        echo -e "Enter the ${yellow}subscription port${plain} (leave blank for existing/default value):"
        read config_subPort
        echo -e "Enter the ${yellow}subscription path${plain} (leave blank for existing/default value):"
        read config_subPath

        echo -e "${yellow}Initializing, please wait...${plain}"
        params=""
        [ -z "$config_port" ] || params="$params -port $config_port"
        [ -z "$config_path" ] || params="$params -path $config_path"
        [ -z "$config_subPort" ] || params="$params -subPort $config_subPort"
        [ -z "$config_subPath" ] || params="$params -subPath $config_subPath"
        if [[ -n "$params" ]]; then
            /usr/local/s-ui/sui setting ${params}
        fi

        read -p "Do you want to change admin credentials [y/n]? " admin_confirm
        if [[ "${admin_confirm}" == "y" || "${admin_confirm}" == "Y" ]]; then
            read -p "Please set up your username: " config_account
            read -p "Please set up your password: " config_password
            echo -e "${yellow}Initializing, please wait...${plain}"
            /usr/local/s-ui/sui admin -username "${config_account}" -password "${config_password}"
        else
            echo -e "${yellow}Your current admin credentials:${plain}"
            /usr/local/s-ui/sui admin -show
        fi
    else
        if [[ ! -f "/usr/local/s-ui/db/s-ui.db" ]]; then
            local usernameTemp=$(head -c 6 /dev/urandom | base64 | tr -dc 'a-zA-Z0-9')
            local passwordTemp=$(head -c 6 /dev/urandom | base64 | tr -dc 'a-zA-Z0-9')
            echo -e "This is a fresh installation; generated random login credentials:"
            echo -e "###############################################"
            echo -e "${green}username: ${usernameTemp}${plain}"
            echo -e "${green}password: ${passwordTemp}${plain}"
            echo -e "###############################################"
            echo -e "${yellow}Type ${green}s-ui${yellow} anytime to manage or reset credentials${plain}"
            /usr/local/s-ui/sui admin -username "${usernameTemp}" -password "${passwordTemp}"
        else
            echo -e "${green}Upgrade complete: existing database & settings preserved.${plain}"
        fi
    fi
}

prepare_services() {
    if [[ -f "/etc/systemd/system/sing-box.service" ]]; then
        echo -e "${yellow}Stopping legacy sing-box service...${plain}"
        systemctl stop sing-box
        rm -f /usr/local/s-ui/bin/sing-box /usr/local/s-ui/bin/runSingbox.sh /usr/local/s-ui/bin/signal
    fi
    systemctl daemon-reload
}

resolve_package() {
    local pkg_name="s-ui-linux-${ARCH_NAME}.tar.gz"
    local target_tar="/tmp/${pkg_name}"

    # Auto-detect local package if none explicitly passed
    if [[ -z "${LOCAL_TAR}" && -z "${CUSTOM_URL}" && -z "${TARGET_VERSION}" ]]; then
        for candidate in "${cur_dir}/${pkg_name}" "/root/${pkg_name}" "/tmp/${pkg_name}"; do
            if [[ -f "${candidate}" ]]; then
                LOCAL_TAR="${candidate}"
                echo -e "${green}Detected local offline package: ${LOCAL_TAR}${plain}"
                break
            fi
        done
    fi

    if [[ -n "${LOCAL_TAR}" ]]; then
        if [[ ! -f "${LOCAL_TAR}" ]]; then
            echo -e "${red}Local package not found: ${LOCAL_TAR}${plain}"
            exit 1
        fi
        if [[ "${LOCAL_TAR}" != "${target_tar}" ]]; then
            cp -f "${LOCAL_TAR}" "${target_tar}"
        fi
        VERSION_LABEL="custom-local"
        return 0
    fi

    if [[ -n "${CUSTOM_URL}" ]]; then
        echo -e "${green}Downloading from custom URL: ${CUSTOM_URL}${plain}"
        curl -fL --retry 3 -o "${target_tar}" "${CUSTOM_URL}" || wget -N --no-check-certificate -O "${target_tar}" "${CUSTOM_URL}"
        if [[ $? -ne 0 || ! -s "${target_tar}" ]]; then
            echo -e "${red}Failed to download package from ${CUSTOM_URL}${plain}"
            exit 1
        fi
        VERSION_LABEL="custom-url"
        return 0
    fi

    if [[ -z "${TARGET_VERSION}" ]]; then
        TARGET_VERSION=$(curl -fsSL "https://api.github.com/repos/${CUSTOM_REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
        if [[ -z "${TARGET_VERSION}" ]]; then
            echo -e "${red}Failed to fetch latest version from GitHub repo ${CUSTOM_REPO}.${plain}"
            echo -e "${yellow}Tip: Pass --file /path/to/${pkg_name} or --url <download_url>${plain}"
            exit 1
        fi
    fi

    local dl_url="https://github.com/${CUSTOM_REPO}/releases/download/${TARGET_VERSION}/${pkg_name}"
    echo -e "${green}Downloading s-ui ${TARGET_VERSION} from ${dl_url}...${plain}"
    curl -fL --retry 3 -o "${target_tar}" "${dl_url}" || wget -N --no-check-certificate -O "${target_tar}" "${dl_url}"
    if [[ $? -ne 0 || ! -s "${target_tar}" ]]; then
        echo -e "${red}Download failed: ${dl_url}${plain}"
        exit 1
    fi
    VERSION_LABEL="${TARGET_VERSION}"
}

install_s_ui() {
    resolve_package

    local work_dir
    work_dir=$(mktemp -d /tmp/s-ui-install.XXXXXX)
    local pkg_tar="/tmp/s-ui-linux-${ARCH_NAME}.tar.gz"

    if [[ -e /usr/local/s-ui/ ]]; then
        echo -e "${yellow}Stopping running s-ui service for upgrade...${plain}"
        systemctl stop s-ui 2>/dev/null || true
    fi

    # Backup existing database before upgrading
    if [[ -f "/usr/local/s-ui/db/s-ui.db" ]]; then
        local bak_path="/usr/local/s-ui/db/s-ui.db.bak.$(date +%Y%m%d%H%M%S)"
        cp -f "/usr/local/s-ui/db/s-ui.db" "${bak_path}"
        echo -e "${green}Backed up existing database to ${bak_path}${plain}"
    fi

    tar -zxvf "${pkg_tar}" -C "${work_dir}"
    if [[ $? -ne 0 || ! -f "${work_dir}/s-ui/sui" ]]; then
        echo -e "${red}Failed to extract valid s-ui package from ${pkg_tar}${plain}"
        rm -rf "${work_dir}"
        exit 1
    fi

    chmod +x "${work_dir}/s-ui/sui" "${work_dir}/s-ui/s-ui.sh"
    cp -f "${work_dir}/s-ui/s-ui.sh" /usr/bin/s-ui
    chmod +x /usr/bin/s-ui
    mkdir -p /usr/local/s-ui
    cp -rf "${work_dir}/s-ui/"* /usr/local/s-ui/
    cp -f "${work_dir}/s-ui/"*.service /etc/systemd/system/

    rm -rf "${work_dir}"
    if [[ -z "${LOCAL_TAR}" ]]; then
        rm -f "${pkg_tar}"
    fi

    config_after_install
    prepare_services

    systemctl enable s-ui --now

    echo -e ""
    echo -e "${green}s-ui (${VERSION_LABEL})${plain} installation finished and service started!"
    echo -e "You may access the Panel with following URL(s):${green}"
    /usr/local/s-ui/sui uri
    echo -e "${plain}"
    s-ui help
}

echo -e "${green}Executing S-UI installer...${plain}"
install_base
install_s_ui
