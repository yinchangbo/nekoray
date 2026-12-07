#include "edit_custom.h"
#include "ui_edit_custom.h"

#include "3rdparty/qv2ray/v2/ui/widgets/editors/w_JsonEditor.hpp"
#include "fmt/CustomBean.hpp"
#include "fmt/Preset.hpp"
#include "db/ConfigBuilder.hpp"
#include "db/Database.hpp"
#include "main/CoreConfigTool.hpp"

#include <QMessageBox>
#include <QClipboard>
#include <QFile>
#include <QFileDialog>
#include <QPushButton>
#include <QJsonDocument>

EditCustom::EditCustom(QWidget *parent) : QWidget(parent), ui(new Ui::EditCustom) {
    ui->setupUi(this);
    ui->config_simple->setPlaceholderText(
        "example:\n"
        "  server-address: \"127.0.0.1:%mapping_port%\"\n"
        "  listen-address: \"127.0.0.1\"\n"
        "  listen-port: %socks_port%\n"
        "  host: your-domain.com\n"
        "  sni: your-domain.com\n");
}

EditCustom::~EditCustom() {
    delete ui;
}

#define SAVE_CUSTOM_BEAN                            \
    P_SAVE_COMBO_STRING(core)                       \
    bean->command = ui->command->text().split(" "); \
    P_SAVE_STRING_PLAIN(config_simple)              \
    P_SAVE_COMBO_STRING(config_suffix)              \
    P_SAVE_INT(mapping_port)                        \
    P_SAVE_INT(socks_port)

void EditCustom::onStart(std::shared_ptr<NekoGui::ProxyEntity> _ent) {
    this->ent = _ent;
    auto bean = this->ent->CustomBean();

    // load known core
    auto core_map = QString2QJsonObject(NekoGui::dataStore->extraCore->core_map);
    for (const auto &key: core_map.keys()) {
        ui->core->addItem(key);
    }
    if (preset_core == "internal") {
        preset_command = preset_config = "";
        ui->config_simple->setPlaceholderText(
            "{\n"
            "    \"type\": \"socks\",\n"
            "    // ...\n"
            "}");
    } else if (preset_core == "internal-full") {
        preset_command = preset_config = "";
        ui->config_simple->setPlaceholderText(
            "{\n"
            "    \"inbounds\": [],\n"
            "    \"outbounds\": []\n"
            "}");
    }

    // load core ui
    P_LOAD_COMBO_STRING(core)
    ui->command->setText(bean->command.join(" "));
    ui->config_simple->setPlainText(bean->config_simple);
    P_LOAD_COMBO_STRING(config_suffix)
    P_LOAD_INT(mapping_port)
    P_LOAD_INT(socks_port)

    // custom external
    if (!bean->core.isEmpty()) {
        ui->core->setDisabled(true);
    } else if (!preset_core.isEmpty()) {
        bean->core = preset_core;
        ui->core->setDisabled(true);
        ui->core->setCurrentText(preset_core);
        ui->command->setText(preset_command);
        ui->config_simple->setPlainText(preset_config);
    }

    // custom internal
    if (preset_core == "internal" || preset_core == "internal-full") {
        ui->core->hide();
        if (preset_core == "internal") {
            ui->core_l->setText(tr("Outbound JSON, please read the documentation."));
        } else {
            ui->core_l->setText(tr("Please fill the complete config."));
        }
        ui->w_ext1->hide();
        ui->w_ext2->hide();
    }

    // Native profiles are checked by the exact installed core, via stdin.
    const bool fullConfig = preset_core == "internal-full";
    const bool nativeConfig = fullConfig || preset_core == "internal";
    if (!nativeConfig) {
        ui->preview->hide();
        ui->core_l->setText(tr("Legacy external configuration (not runnable in single-core mode)"));
        return;
    }

    ui->preview->setText(tr("Validate with sing-box"));
    connect(ui->preview, &QPushButton::clicked, this, [this, fullConfig] {
        QString error;
        auto input = ui->config_simple->toPlainText().toUtf8();
        if (!fullConfig) {
            QJsonParseError parse;
            auto json = QJsonDocument::fromJson(input, &parse);
            if (!json.isObject()) {
                QMessageBox::warning(this, tr("Invalid outbound"), parse.errorString());
                return;
            }
            auto outbound = json.object();
            if (!outbound.contains("tag")) outbound["tag"] = "preview";
            const QJsonObject config{
                {"outbounds", QJsonArray{outbound}},
                {"dns", QJsonObject{{"servers", QJsonArray{QJsonObject{{"type", "local"}, {"tag", "local"}}}}}},
                {"route", QJsonObject{{"default_domain_resolver", "local"}}},
            };
            input = QJsonDocument(config).toJson(QJsonDocument::Compact);
        }
        NekoGui::RunCoreConfigTool({"--disable-color", "check", "-c", "stdin"}, input, error);
        if (error.isEmpty()) {
            QMessageBox::information(this, tr("sing-box"), tr("Configuration accepted by the installed core."));
        } else {
            QMessageBox::warning(this, tr("Configuration check"), error);
        }
    });
    if (fullConfig) {
        auto open = new QPushButton(tr("Open JSON…"), this);
        ui->horizontalLayout->addWidget(open);
        connect(open, &QPushButton::clicked, this, [this] {
            auto path = QFileDialog::getOpenFileName(this, tr("Open sing-box configuration"), {}, tr("JSON (*.json *.jsonc);;All files (*)"));
            if (path.isEmpty()) return;
            QFile file(path);
            if (!file.open(QIODevice::ReadOnly)) {
                QMessageBox::warning(this, tr("Open configuration"), file.errorString());
                return;
            }
            // Keep the source file intact. Imports become editable profile text.
            ui->config_simple->setPlainText(QString::fromUtf8(file.readAll()));
        });
        auto schema = new QPushButton(tr("Copy core schema"), this);
        ui->horizontalLayout->addWidget(schema);
        connect(schema, &QPushButton::clicked, this, [this] {
            QString error;
            auto output = NekoGui::RunCoreConfigTool({"schema"}, {}, error);
            if (!error.isEmpty()) {
                QMessageBox::warning(this, tr("Core schema"), error);
                return;
            }
            QApplication::clipboard()->setText(QString::fromUtf8(output));
            QMessageBox::information(this, tr("Core schema"), tr("The installed core's JSON schema was copied."));
        });
    }
}

bool EditCustom::onEnd() {
    if (get_edit_text_name().isEmpty()) {
        MessageBoxWarning(software_name, tr("Name cannot be empty."));
        return false;
    }
    if (ui->core->currentText().isEmpty()) {
        MessageBoxWarning(software_name, tr("Please pick a core."));
        return false;
    }

    auto bean = this->ent->CustomBean();

    SAVE_CUSTOM_BEAN

    return true;
}

void EditCustom::on_as_json_clicked() {
    auto editor = new JsonEditor(QString2QJsonObject(ui->config_simple->toPlainText()), this);
    auto result = editor->OpenEditor();
    if (!result.isEmpty()) {
        ui->config_simple->setPlainText(QJsonObject2QString(result, false));
    }
}
