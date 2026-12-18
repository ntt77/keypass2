import { ButtonGroup, Button, Intent, Icon } from '@blueprintjs/core';

interface PaletteCategoriesProps {
  categories: string[];
  selectedCategory: string;
  onSelectCategory: (category: string) => void;
}

export const PaletteCategories = ({ categories, selectedCategory, onSelectCategory }: PaletteCategoriesProps) => {
  return (
    <div
      className="palette-categories"
      onWheel={(e) => {
        if (e.deltaY !== 0) {
          e.currentTarget.scrollLeft += e.deltaY;
        }
      }}
    >
      <ButtonGroup variant="minimal">
        {categories.map((cat) => (
          <Button key={cat} size="small" active={selectedCategory === cat} intent={selectedCategory === cat ? Intent.PRIMARY : Intent.NONE} onClick={() => onSelectCategory(cat)}>
            {cat}
          </Button>
        ))}
      </ButtonGroup>
    </div>
  );
};
