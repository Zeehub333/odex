import * as React from "react";
import "../../components.css";
import type { InputProps } from "../../props";

export interface SearchableOption { label: string; value: string | number; disabled?: boolean; [key: string]: unknown }
export interface SearchableSelectProps extends Omit<InputProps<string | number | Array<string | number>>, "dataSource" | "data-source"> {
  name?: string;
  label?: string;
  value?: string | number | Array<string | number>;
  options?: SearchableOption[];
  dataSource?: "local" | "async" | (() => Promise<SearchableOption[]>);
  multiple?: boolean;
  searchable?: boolean;
  placeholder?: string;
  disabled?: boolean;
  clearable?: boolean;
  onChange?: (value: string | number | Array<string | number>) => void;
  onSearch?: (query: string) => void;
  className?: string;
  "data-source"?: string;
}

interface SearchableSelectState { open: boolean; query: string; activeIndex: number }

export class SearchableSelectBase extends React.Component<SearchableSelectProps, SearchableSelectState> {
  public state: SearchableSelectState = { open: false, query: "", activeIndex: 0 };

  public static normalize(value: string): string {
    return value.normalize("NFKD").replace(/[\u064B-\u065F\u0670]/g, "").replace(/[أإآ]/g, "ا").replace(/ة/g, "ه").replace(/[^\p{L}\p{N}\s]/gu, "").trim().toLocaleLowerCase();
  }

  private getOptions(): SearchableOption[] {
    const query = SearchableSelectBase.normalize(this.state.query);
    return (this.props.options ?? []).filter((option) => !query || SearchableSelectBase.normalize(option.label).includes(query));
  }

  private select = (option: SearchableOption): void => {
    if (option.disabled) return;
    if (this.props.multiple) {
      const current = Array.isArray(this.props.value) ? this.props.value : [];
      const next = current.includes(option.value) ? current.filter((value) => value !== option.value) : [...current, option.value];
      this.props.onChange?.(next);
    } else {
      this.props.onChange?.(option.value);
      this.setState({ open: false });
    }
  };

  public render(): React.ReactNode {
    const options = this.getOptions();
    const selected = Array.isArray(this.props.value) ? this.props.value : [];
    return React.createElement("div", { className: `uisdk-searchable-select uisdk-rtl ${this.props.className ?? ""}` },
      this.props.label ? React.createElement("label", { className: "uisdk-field-label" }, this.props.label) : null,
      React.createElement("input", {
        className: "uisdk-control", name: this.props.name, disabled: this.props.disabled,
        value: this.state.query, placeholder: this.props.placeholder,
        "data-source": this.props["data-source"] ?? this.props.dataSource,
        onFocus: () => this.setState({ open: true }),
        onChange: (event: React.ChangeEvent<HTMLInputElement>) => {
          this.setState({ query: event.target.value });
          this.props.onSearch?.(event.target.value);
        },
        onKeyDown: (event: React.KeyboardEvent<HTMLInputElement>) => {
          if (event.key === "Escape") this.setState({ open: false });
          if (event.key === "Enter" && options[this.state.activeIndex]) this.select(options[this.state.activeIndex]);
          if (event.key === "ArrowDown") this.setState((state) => ({ activeIndex: Math.min(state.activeIndex + 1, options.length - 1) }));
          if (event.key === "ArrowUp") this.setState((state) => ({ activeIndex: Math.max(state.activeIndex - 1, 0) }));
        }
      }),
      this.props.clearable ? React.createElement("button", { type: "button", onClick: () => this.props.onChange?.(this.props.multiple ? [] : ""), "aria-label": "Clear" }, "×") : null,
      this.state.open ? React.createElement("div", { className: "uisdk-menu", role: "listbox" },
        options.map((option, index) => React.createElement("button", {
          type: "button", key: String(option.value), className: "uisdk-option",
          role: "option", "aria-selected": this.props.multiple ? selected.includes(option.value) : this.props.value === option.value,
          disabled: option.disabled, onClick: () => this.select(option)
        }, option.label))
      ) : null
    );
  }
}
