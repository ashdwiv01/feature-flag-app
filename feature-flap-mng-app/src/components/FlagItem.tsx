type FlagItemProps = {
  name?: string;
};

function FlagItem({ name = "Flag Item" }: FlagItemProps) {
  return <div>{name}</div>;
}

export default FlagItem;
